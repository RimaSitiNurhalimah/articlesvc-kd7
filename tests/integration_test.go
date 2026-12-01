package tests

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"articlesvc-kd7/internal/cache"
	"articlesvc-kd7/internal/config"
	"articlesvc-kd7/internal/handler"
	"articlesvc-kd7/internal/repository"
	"articlesvc-kd7/internal/service"
)

func TestArticleAPIIntegration(t *testing.T) {
	cfg := config.Load()

	db, err := repository.NewPostgres(cfg.DatabaseURL)
	if err != nil {
		t.Skipf("PostgreSQL tidak tersedia: %v", err)
	}
	defer db.Close()

	redisClient, err := cache.NewRedis(cfg.RedisAddr, cfg.RedisPass, cfg.RedisDB)
	if err != nil {
		t.Skipf("Redis tidak tersedia: %v", err)
	}
	defer redisClient.Close()

	repo := repository.NewArticleRepository(db)
	repo.SetRedis(redisClient)

	svc := service.NewArticleService(repo)
	h := handler.NewArticleHandler(svc)

	mux := http.NewServeMux()
	mux.HandleFunc("/articles", func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodPost:
			h.CreateArticle(w, r)
		case http.MethodGet:
			h.ListArticles(w, r)
		default:
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		}
	})

	t.Run("POST artikel berhasil", func(t *testing.T) {
		body := map[string]any{
			"title":     "Integration Test Article",
			"body":      "Artikel untuk pengujian integrasi API.",
			"author_id": 1,
		}

		jsonBody, err := json.Marshal(body)
		if err != nil {
			t.Fatalf("gagal membuat JSON: %v", err)
		}

		req := httptest.NewRequest(
			http.MethodPost,
			"/articles",
			bytes.NewBuffer(jsonBody),
		)

		req.Header.Set("Content-Type", "application/json")

		// Membuat idempotency key unik setiap test dijalankan.
		idempotencyKey := fmt.Sprintf(
			"integration-test-create-%d",
			time.Now().UnixNano(),
		)
		req.Header.Set("Idempotency-Key", idempotencyKey)

		rec := httptest.NewRecorder()
		mux.ServeHTTP(rec, req)

		if rec.Code != http.StatusCreated {
			t.Fatalf(
				"status seharusnya 201, didapat %d: %s",
				rec.Code,
				rec.Body.String(),
			)
		}
	})

	t.Run("GET daftar artikel berhasil", func(t *testing.T) {
		req := httptest.NewRequest(
			http.MethodGet,
			"/articles?page=1&limit=10",
			nil,
		)

		rec := httptest.NewRecorder()
		mux.ServeHTTP(rec, req)

		if rec.Code != http.StatusOK {
			t.Fatalf(
				"status seharusnya 200, didapat %d",
				rec.Code,
			)
		}

		var response map[string]any
		if err := json.Unmarshal(rec.Body.Bytes(), &response); err != nil {
			t.Fatalf("response bukan JSON valid: %v", err)
		}

		if _, exists := response["data"]; !exists {
			t.Fatal("response tidak memiliki field data")
		}
	})

	t.Run("POST artikel tanpa judul ditolak", func(t *testing.T) {
		body := map[string]any{
			"title":     "",
			"body":      "Isi artikel",
			"author_id": 1,
		}

		jsonBody, err := json.Marshal(body)
		if err != nil {
			t.Fatalf("gagal membuat JSON: %v", err)
		}

		req := httptest.NewRequest(
			http.MethodPost,
			"/articles",
			bytes.NewBuffer(jsonBody),
		)

		req.Header.Set("Content-Type", "application/json")

		rec := httptest.NewRecorder()
		mux.ServeHTTP(rec, req)

		if rec.Code != http.StatusBadRequest {
			t.Fatalf(
				"status seharusnya 400, didapat %d",
				rec.Code,
			)
		}
	})
}
