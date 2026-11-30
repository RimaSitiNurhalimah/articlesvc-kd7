
package service

import (
	"context"
	"errors"
	"strings"

	"articlesvc-kd7/internal/model"
)

// Interface agar repository bisa diganti mock saat unit test.
type ArticleRepository interface {
	CreateArticle(ctx context.Context, article model.Article, idempotencyKey string) (*model.Article, bool, error)
	ListArticles(ctx context.Context, keyword, author string, limit, offset int) ([]model.Article, error)
}

type ArticleService struct {
	Repository ArticleRepository
}

func NewArticleService(repo ArticleRepository) *ArticleService {
	return &ArticleService{
		Repository: repo,
	}
}

// Membuat artikel baru dengan dukungan idempotency.
func (s *ArticleService) CreateArticle(
	ctx context.Context,
	article model.Article,
	idempotencyKey string,
) (*model.Article, bool, error) {
	article.Title = strings.TrimSpace(article.Title)
	article.Body = strings.TrimSpace(article.Body)
	idempotencyKey = strings.TrimSpace(idempotencyKey)

	if idempotencyKey == "" {
		return nil, false, errors.New("header Idempotency-Key wajib diisi")
	}

	if article.Title == "" {
		return nil, false, errors.New("judul artikel wajib diisi")
	}

	if article.Body == "" {
		return nil, false, errors.New("isi artikel wajib diisi")
	}

	if article.AuthorID <= 0 {
		return nil, false, errors.New("author_id harus berupa angka positif")
	}

	return s.Repository.CreateArticle(ctx, article, idempotencyKey)
}

// Mengambil daftar artikel.
func (s *ArticleService) ListArticles(
	ctx context.Context,
	keyword string,
	author string,
	page int,
	limit int,
) ([]model.Article, error) {
	if page < 1 {
		return nil, errors.New("page minimal 1")
	}

	if limit < 1 {
		return nil, errors.New("limit minimal 1")
	}

	if limit > 100 {
		limit = 100
	}

	offset := (page - 1) * limit

	return s.Repository.ListArticles(
		ctx,
		strings.TrimSpace(keyword),
		strings.TrimSpace(author),
		limit,
		offset,
	)
}
