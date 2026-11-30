package main

import (
	"log"
	"log/slog"
	"net/http"
	"os"
	"time"
	"context"

	"articlesvc-kd7/internal/cache"
	"articlesvc-kd7/internal/config"
	"articlesvc-kd7/internal/handler"
	"articlesvc-kd7/internal/repository"
	"articlesvc-kd7/internal/service"
)

type statusRecorder struct {
	http.ResponseWriter
	status int
}

func (r *statusRecorder) WriteHeader(status int) {
	r.status = status
	r.ResponseWriter.WriteHeader(status)
}

func (r *statusRecorder) Write(data []byte) (int, error) {
	if r.status == 0 {
		r.WriteHeader(http.StatusOK)
	}
	return r.ResponseWriter.Write(data)
}

func main() {
	cfg := config.Load()

	// Koneksi PostgreSQL
	db, err := repository.NewPostgres(cfg.DatabaseURL)
	if err != nil {
		log.Fatalf("Gagal menghubungkan PostgreSQL: %v", err)
	}
	defer db.Close()

	// Koneksi Redis
	redisClient, err := cache.NewRedis(
		cfg.RedisAddr,
		cfg.RedisPass,
		cfg.RedisDB,
	)
	if err != nil {
		log.Fatalf("Gagal menghubungkan Redis: %v", err)
	}
	defer redisClient.Close()

	// Repository
	articleRepo := repository.NewArticleRepository(db)
	articleRepo.SetRedis(redisClient)

	// Service
	articleService := service.NewArticleService(articleRepo)

	// Handler
	articleHandler := handler.NewArticleHandler(articleService)

	// Router HTTP
	mux := http.NewServeMux()

	mux.HandleFunc("/articles", func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodPost:
			articleHandler.CreateArticle(w, r)
		case http.MethodGet:
			articleHandler.ListArticles(w, r)
		default:
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		}
	})

	// Health check
	
	// Health check
	mux.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
			return
		}

		ctx, cancel := context.WithTimeout(r.Context(), 3*time.Second)
		defer cancel()

		if err := db.Ping(ctx); err != nil {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusServiceUnavailable)
			w.Write([]byte(`{"status":"unhealthy","database":"disconnected"}`))
			return
		}

		if err := redisClient.Ping(ctx).Err(); err != nil {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusServiceUnavailable)
			w.Write([]byte(`{"status":"unhealthy","redis":"disconnected"}`))
			return
		}

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{"status":"healthy","database":"connected","redis":"connected"}`))
	})


	
	// Logging request
	loggedMux := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()

		recorder := &statusRecorder{
			ResponseWriter: w,
		}

		mux.ServeHTTP(recorder, r)

		status := recorder.status
		if status == 0 {
			status = http.StatusOK
		}

		slog.Info(
			"HTTP request",
			"method", r.Method,
			"path", r.URL.Path,
			"status", status,
			"duration", time.Since(start).String(),
		)
	})


	// Menjalankan server
	server := &http.Server{
		Addr:         ":" + cfg.Port,
		Handler:      loggedMux,
		ReadTimeout:  10 * time.Second,
		WriteTimeout: 30 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	slog.Info("Article Service berjalan", "port", cfg.Port)

	if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		log.Printf("Server berhenti: %v", err)
		os.Exit(1)
	}
}
