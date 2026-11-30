package handler

import (
	"encoding/json"
	"errors"
	"net/http"
	"strconv"
	"time"

	"articlesvc-kd7/internal/repository"

	"articlesvc-kd7/internal/model"
	"articlesvc-kd7/internal/service"
)

type ArticleHandler struct {
	Service *service.ArticleService
}

func NewArticleHandler(articleService *service.ArticleService) *ArticleHandler {
	return &ArticleHandler{
		Service: articleService,
	}
}

// Helper untuk mengirim respons JSON
func writeJSON(w http.ResponseWriter, statusCode int, data any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(statusCode)
	json.NewEncoder(w).Encode(data)
}

// Helper untuk mengirim pesan error JSON
func writeError(w http.ResponseWriter, statusCode int, message string) {
	writeJSON(w, statusCode, map[string]string{
		"error": message,
	})
}

// POST /articles
func (h *ArticleHandler) CreateArticle(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeError(w, http.StatusMethodNotAllowed, "Method not allowed")
		return
	}

	idempotencyKey := r.Header.Get("Idempotency-Key")
	if idempotencyKey == "" {
		writeError(w, http.StatusBadRequest, "Header Idempotency-Key wajib diisi")
		return
	}

	r.Body = http.MaxBytesReader(w, r.Body, 1<<20)
	defer r.Body.Close()

	var article model.Article

	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()

	if err := decoder.Decode(&article); err != nil {
		writeError(w, http.StatusBadRequest, "Format JSON tidak valid")
		return
	}

	result, created, err := h.Service.CreateArticle(
		r.Context(),
		article,
		idempotencyKey,
	)
	if err != nil {
		if errors.Is(err, repository.ErrIdempotencyConflict) {
			writeError(w, http.StatusConflict, err.Error())
			return
		}

		writeError(w, http.StatusBadRequest, err.Error())
		return
	}

	statusCode := http.StatusCreated
	message := "Artikel berhasil dibuat"

	if !created {
		statusCode = http.StatusOK
		message = "Artikel sebelumnya sudah dibuat"
	}

	writeJSON(w, statusCode, map[string]any{
		"message": message,
		"data":    result,
	})
}

// GET /articles
func (h *ArticleHandler) ListArticles(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeError(w, http.StatusMethodNotAllowed, "Method not allowed")
		return
	}

	query := r.URL.Query()

	keyword := query.Get("query")
	author := query.Get("author")

	page := 1
	limit := 10

	if value := query.Get("page"); value != "" {
		parsed, err := strconv.Atoi(value)
		if err != nil {
			writeError(w, http.StatusBadRequest, "Page harus berupa angka")
			return
		}
		page = parsed
	}

	if value := query.Get("limit"); value != "" {
		parsed, err := strconv.Atoi(value)
		if err != nil {
			writeError(w, http.StatusBadRequest, "Limit harus berupa angka")
			return
		}
		limit = parsed
	}

	articles, err := h.Service.ListArticles(
		r.Context(),
		keyword,
		author,
		page,
		limit,
	)

	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}

	writeJSON(w, http.StatusOK, map[string]any{
		"data":        articles,
		"page":        page,
		"limit":       limit,
		"count":       len(articles),
		"server_time": time.Now(),
	})
}
