package main

import (
	"context"
	"encoding/json"
	"log"
	"net/http"
	"os"
	"time"

	"github.com/Di-Liks/k8s-autodeploy-platform/backend/internal/storage"
)

func main() {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	store, err := storage.New(ctx, env("DATABASE_URL", "postgres://devuser:devpassword@localhost:5432/k8s_autodeploy?sslmode=disable"), env("MINIO_ENDPOINT", "localhost:9000"), env("MINIO_ROOT_USER", "minioadmin"), env("MINIO_ROOT_PASSWORD", "minioadmin"), env("MINIO_SECURE", "false") == "true")
	if err != nil {
		log.Fatalf("storage initialization failed: %v", err)
	}
	defer store.Close()
	mux := http.NewServeMux()
	mux.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		checks := store.Health(r.Context())
		status := http.StatusOK
		for _, value := range checks {
			if value != "ok" {
				status = http.StatusServiceUnavailable
			}
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(status)
		state := "degraded"
		if status == http.StatusOK {
			state = "ok"
		}
		_ = json.NewEncoder(w).Encode(map[string]any{"status": state, "checks": checks})
	})
	addr := env("HTTP_ADDR", ":8080")
	log.Printf("Backend API запущен на %s", addr)
	if err := http.ListenAndServe(addr, mux); err != nil {
		log.Fatalf("Ошибка запуска сервера: %v", err)
	}
}

func env(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return fallback
}
