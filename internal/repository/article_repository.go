package repository

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"articlesvc-kd7/internal/model"

	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/redis/go-redis/v9"
)

type ArticleRepository struct {
	DB    *pgxpool.Pool
	Redis *redis.Client
}

func NewArticleRepository(db *pgxpool.Pool) *ArticleRepository {
	return &ArticleRepository{
		DB: db,
	}
}

func (r *ArticleRepository) SetRedis(client *redis.Client) {
	r.Redis = client
}

// Menyimpan artikel baru
func (r *ArticleRepository) CreateArticle(
	ctx context.Context,
	article model.Article,
) (*model.Article, error) {

	query := `
		INSERT INTO articles_kd7 (title, body, author_id)
		VALUES ($1, $2, $3)
		RETURNING id, title, body, author_id, created_at
	`

	var result model.Article

	err := r.DB.QueryRow(
		ctx,
		query,
		article.Title,
		article.Body,
		article.AuthorID,
	).Scan(
		&result.ID,
		&result.Title,
		&result.Body,
		&result.AuthorID,
		&result.CreatedAt,
	)

	if err != nil {
		var pgErr *pgconn.PgError

		if errors.As(err, &pgErr) {
			if pgErr.Code == "23503" &&
				pgErr.ConstraintName == "fk_articles_author" {
				return nil, errors.New("Author tidak ditemukan")
			}
		}

		return nil, fmt.Errorf("gagal menyimpan artikel: %w", err)
	}

	// Perbarui versi cache setelah artikel berhasil dibuat.
	if r.Redis != nil {
		_ = r.Redis.Incr(ctx, "articles:cache:version").Err()
	}

	return &result, nil
}

// Mengambil daftar artikel dengan Redis Cache
func (r *ArticleRepository) ListArticles(
	ctx context.Context,
	keyword string,
	author string,
	limit int,
	offset int,
) ([]model.Article, error) {

	cacheVersion := "0"
	cacheAvailable := false

	// Memeriksa versi cache di Redis.
	if r.Redis != nil {
		version, err := r.Redis.Get(
			ctx,
			"articles:cache:version",
		).Result()

		if err == nil {
			cacheVersion = version
			cacheAvailable = true
		} else if errors.Is(err, redis.Nil) {
			cacheAvailable = true
		}
	}

	// Membuat key cache berdasarkan parameter pencarian.
	cacheInput := fmt.Sprintf(
		"%s|%s|%d|%d",
		keyword,
		author,
		limit,
		offset,
	)

	cacheHash := fmt.Sprintf("%x", sha256.Sum256([]byte(cacheInput)))
	cacheKey := "articles:list:" + cacheVersion + ":" + cacheHash

	// Mengecek apakah data tersedia di Redis.
	if cacheAvailable {
		cachedData, err := r.Redis.Get(ctx, cacheKey).Result()

		if err == nil {
			var articles []model.Article

			if json.Unmarshal([]byte(cachedData), &articles) == nil {
				return articles, nil
			}

			// Menghapus cache yang formatnya tidak valid.
			_ = r.Redis.Del(ctx, cacheKey).Err()
		}
	}

	// Jika cache tidak tersedia, ambil data dari PostgreSQL.
	query := `
		SELECT
			ar.id,
			ar.title,
			ar.body,
			ar.author_id,
			au.name,
			ar.created_at
		FROM articles_kd7 ar
		JOIN authors au ON au.id = ar.author_id
		WHERE 1=1
	`

	args := []any{}

	if keyword != "" {
		args = append(args, keyword)
		query += fmt.Sprintf(
			" AND ar.search_vector @@ websearch_to_tsquery('simple', $%d)",
			len(args),
		)
	}

	if author != "" {
		args = append(args, "%"+author+"%")
		query += fmt.Sprintf(
			" AND ar.author_id IN (SELECT id FROM authors WHERE name ILIKE $%d)",
			len(args),
		)
	}

	query += " ORDER BY ar.created_at DESC, ar.id DESC"

	args = append(args, limit)
	query += fmt.Sprintf(" LIMIT $%d", len(args))

	args = append(args, offset)
	query += fmt.Sprintf(" OFFSET $%d", len(args))

	rows, err := r.DB.Query(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("gagal mengambil artikel: %w", err)
	}
	defer rows.Close()

	articles := []model.Article{}

	for rows.Next() {
		var article model.Article

		err := rows.Scan(
			&article.ID,
			&article.Title,
			&article.Body,
			&article.AuthorID,
			&article.Author,
			&article.CreatedAt,
		)

		if err != nil {
			return nil, fmt.Errorf("gagal membaca data artikel: %w", err)
		}

		articles = append(articles, article)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("terjadi kesalahan saat membaca artikel: %w", err)
	}

	// Menyimpan hasil PostgreSQL ke Redis selama 60 detik.
	if cacheAvailable {
		jsonData, err := json.Marshal(articles)

		if err == nil {
			_ = r.Redis.Set(
				ctx,
				cacheKey,
				jsonData,
				60*time.Second,
			).Err()
		}
	}

	return articles, nil
}
