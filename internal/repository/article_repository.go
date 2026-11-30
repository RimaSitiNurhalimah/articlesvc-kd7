package repository

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"articlesvc-kd7/internal/model"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/redis/go-redis/v9"
)

var ErrIdempotencyConflict = errors.New("Idempotency-Key sudah digunakan untuk request berbeda")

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

// Membuat artikel dengan transaksi dan idempotency.
func (r *ArticleRepository) CreateArticle(
	ctx context.Context,
	article model.Article,
	idempotencyKey string,
) (*model.Article, bool, error) {

	requestData, err := json.Marshal(struct {
		Title    string `json:"title"`
		Body     string `json:"body"`
		AuthorID int64  `json:"author_id"`
	}{
		Title:    article.Title,
		Body:     article.Body,
		AuthorID: article.AuthorID,
	})
	if err != nil {
		return nil, false, fmt.Errorf("gagal membuat hash request: %w", err)
	}

	requestHash := fmt.Sprintf("%x", sha256.Sum256(requestData))

	tx, err := r.DB.Begin(ctx)
	if err != nil {
		return nil, false, fmt.Errorf("gagal memulai transaksi: %w", err)
	}
	defer tx.Rollback(ctx)

	// Mencoba mendaftarkan idempotency key.
	var insertedKey string

	err = tx.QueryRow(ctx, `
		INSERT INTO idempotency_keys (idempotency_key, request_hash)
		VALUES ($1, $2)
		ON CONFLICT (idempotency_key) DO NOTHING
		RETURNING idempotency_key
	`, idempotencyKey, requestHash).Scan(&insertedKey)

	if errors.Is(err, pgx.ErrNoRows) {
		// Key sudah pernah digunakan.
		var storedHash string
		var responseBody []byte

		err = tx.QueryRow(ctx, `
			SELECT request_hash, response_body
			FROM idempotency_keys
			WHERE idempotency_key = $1
			FOR UPDATE
		`, idempotencyKey).Scan(&storedHash, &responseBody)

		if err != nil {
			return nil, false, fmt.Errorf("gagal memeriksa idempotency key: %w", err)
		}

		if storedHash != requestHash {
			return nil, false, ErrIdempotencyConflict
		}

		if len(responseBody) == 0 {
			return nil, false, errors.New("respons idempotency belum tersedia")
		}

		var previousArticle model.Article
		if err := json.Unmarshal(responseBody, &previousArticle); err != nil {
			return nil, false, fmt.Errorf("gagal membaca respons sebelumnya: %w", err)
		}

		if err := tx.Commit(ctx); err != nil {
			return nil, false, fmt.Errorf("gagal menyelesaikan transaksi: %w", err)
		}

		return &previousArticle, false, nil
	}

	if err != nil {
		return nil, false, fmt.Errorf("gagal menyimpan idempotency key: %w", err)
	}

	// Membuat artikel baru.
	query := `
		INSERT INTO articles_kd7 (title, body, author_id)
		VALUES ($1, $2, $3)
		RETURNING id, title, body, author_id, created_at
	`

	var result model.Article

	err = tx.QueryRow(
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
				return nil, false, errors.New("Author tidak ditemukan")
			}
		}

		return nil, false, fmt.Errorf("gagal menyimpan artikel: %w", err)
	}

	// Menyimpan respons artikel pada idempotency key.
	responseBody, err := json.Marshal(result)
	if err != nil {
		return nil, false, fmt.Errorf("gagal membuat respons artikel: %w", err)
	}

	_, err = tx.Exec(ctx, `
		UPDATE idempotency_keys
		SET response_body = $1, response_status = $2
		WHERE idempotency_key = $3
	`, responseBody, 201, idempotencyKey)

	if err != nil {
		return nil, false, fmt.Errorf("gagal menyimpan respons idempotency: %w", err)
	}

	// Artikel dan idempotency key disimpan secara bersamaan.
	if err := tx.Commit(ctx); err != nil {
		return nil, false, fmt.Errorf("gagal menyelesaikan transaksi: %w", err)
	}

	// Perbarui versi cache setelah transaksi berhasil.
	if r.Redis != nil {
		_ = r.Redis.Incr(ctx, "articles:cache:version").Err()
	}

	return &result, true, nil
}

// Mengambil daftar artikel dengan Redis Cache.
func (r *ArticleRepository) ListArticles(
	ctx context.Context,
	keyword string,
	author string,
	limit int,
	offset int,
) ([]model.Article, error) {

	cacheVersion := "0"
	cacheAvailable := false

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

	cacheInput := fmt.Sprintf(
		"%s|%s|%d|%d",
		keyword,
		author,
		limit,
		offset,
	)

	cacheHash := fmt.Sprintf("%x", sha256.Sum256([]byte(cacheInput)))
	cacheKey := "articles:list:" + cacheVersion + ":" + cacheHash

	if cacheAvailable {
		cachedData, err := r.Redis.Get(ctx, cacheKey).Result()

		if err == nil {
			var articles []model.Article

			if json.Unmarshal([]byte(cachedData), &articles) == nil {
				return articles, nil
			}

			_ = r.Redis.Del(ctx, cacheKey).Err()
		}
	}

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
