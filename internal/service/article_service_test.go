
package service

import (
	"context"
	"errors"
	"testing"

	"articlesvc-kd7/internal/model"
)

type mockArticleRepository struct {
	createdArticle *model.Article
	listedArticles []model.Article
	createError    error
	listError      error
	lastKeyword    string
	lastAuthor     string
	lastLimit      int
	lastOffset     int
	lastIdempotencyKey string
}

func (m *mockArticleRepository) CreateArticle(
	ctx context.Context,
	article model.Article,
	idempotencyKey string,
) (*model.Article, bool, error) {
	m.lastIdempotencyKey = idempotencyKey

	if m.createError != nil {
		return nil, false, m.createError
	}

	m.createdArticle = &article
	return &article, true, nil
}

func (m *mockArticleRepository) ListArticles(
	ctx context.Context,
	keyword string,
	author string,
	limit int,
	offset int,
) ([]model.Article, error) {
	m.lastKeyword = keyword
	m.lastAuthor = author
	m.lastLimit = limit
	m.lastOffset = offset

	if m.listError != nil {
		return nil, m.listError
	}

	return m.listedArticles, nil
}

func TestCreateArticleSuccess(t *testing.T) {
	repo := &mockArticleRepository{}
	svc := NewArticleService(repo)

	article := model.Article{
		Title:    "  Belajar Golang  ",
		Body:     "  Artikel backend  ",
		AuthorID: 1,
	}

	result, created, err := svc.CreateArticle(
		context.Background(),
		article,
		"test-success-001",
	)

	if err != nil {
		t.Fatalf("tidak seharusnya terjadi error: %v", err)
	}

	if !created {
		t.Error("artikel seharusnya dibuat")
	}

	if result.Title != "Belajar Golang" {
		t.Errorf("judul tidak sesuai: %s", result.Title)
	}

	if result.Body != "Artikel backend" {
		t.Errorf("isi tidak sesuai: %s", result.Body)
	}

	if repo.lastIdempotencyKey != "test-success-001" {
		t.Error("Idempotency-Key tidak diteruskan ke repository")
	}
}

func TestCreateArticleValidation(t *testing.T) {
	tests := []struct {
		name    string
		article model.Article
		wantErr string
	}{
		{
			name:    "judul kosong",
			article: model.Article{Body: "Isi artikel", AuthorID: 1},
			wantErr: "judul artikel wajib diisi",
		},
		{
			name:    "isi kosong",
			article: model.Article{Title: "Judul", AuthorID: 1},
			wantErr: "isi artikel wajib diisi",
		},
		{
			name:    "author tidak valid",
			article: model.Article{Title: "Judul", Body: "Isi", AuthorID: 0},
			wantErr: "author_id harus berupa angka positif",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			svc := NewArticleService(&mockArticleRepository{})

			_, _, err := svc.CreateArticle(
				context.Background(),
				tt.article,
				"test-validation-001",
			)

			if err == nil || err.Error() != tt.wantErr {
				t.Fatalf("error yang diharapkan %q, didapat %v", tt.wantErr, err)
			}
		})
	}
}

func TestCreateArticleMissingIdempotencyKey(t *testing.T) {
	svc := NewArticleService(&mockArticleRepository{})

	_, _, err := svc.CreateArticle(
		context.Background(),
		model.Article{
			Title:    "Judul",
			Body:     "Isi",
			AuthorID: 1,
		},
		"",
	)

	if err == nil || err.Error() != "header Idempotency-Key wajib diisi" {
		t.Fatalf("Idempotency-Key kosong seharusnya ditolak, didapat %v", err)
	}
}

func TestCreateArticleRepositoryError(t *testing.T) {
	repo := &mockArticleRepository{
		createError: errors.New("database error"),
	}
	svc := NewArticleService(repo)

	_, _, err := svc.CreateArticle(
		context.Background(),
		model.Article{
			Title:    "Judul",
			Body:     "Isi",
			AuthorID: 1,
		},
		"test-error-001",
	)

	if err == nil {
		t.Fatal("seharusnya mengembalikan error repository")
	}
}

func TestListArticlesSuccess(t *testing.T) {
	repo := &mockArticleRepository{
		listedArticles: []model.Article{
			{ID: 1, Title: "Artikel Golang"},
		},
	}
	svc := NewArticleService(repo)

	result, err := svc.ListArticles(
		context.Background(),
		" Golang ",
		" Rima ",
		2,
		10,
	)

	if err != nil {
		t.Fatalf("tidak seharusnya terjadi error: %v", err)
	}

	if len(result) != 1 {
		t.Fatalf("jumlah artikel seharusnya 1, didapat %d", len(result))
	}

	if repo.lastKeyword != "Golang" || repo.lastAuthor != "Rima" {
		t.Error("keyword dan author seharusnya sudah dibersihkan dari spasi")
	}

	if repo.lastLimit != 10 || repo.lastOffset != 10 {
		t.Errorf("limit/offset tidak sesuai: %d/%d", repo.lastLimit, repo.lastOffset)
	}
}

func TestListArticlesValidation(t *testing.T) {
	svc := NewArticleService(&mockArticleRepository{})

	_, err := svc.ListArticles(context.Background(), "", "", 0, 10)
	if err == nil {
		t.Error("page 0 seharusnya ditolak")
	}

	_, err = svc.ListArticles(context.Background(), "", "", 1, 0)
	if err == nil {
		t.Error("limit 0 seharusnya ditolak")
	}
}

func TestListArticlesLimitMaximum(t *testing.T) {
	repo := &mockArticleRepository{}
	svc := NewArticleService(repo)

	_, err := svc.ListArticles(context.Background(), "", "", 1, 500)

	if err != nil {
		t.Fatalf("tidak seharusnya terjadi error: %v", err)
	}

	if repo.lastLimit != 100 {
		t.Errorf("limit seharusnya dibatasi menjadi 100, didapat %d", repo.lastLimit)
	}
}
