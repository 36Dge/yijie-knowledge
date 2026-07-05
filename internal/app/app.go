package app

import (
	"encoding/json"
	"net/http"
	"os"
)

const ServiceName = "yijie-knowledge"

type Config struct {
	Environment string `json:"environment"`
	Port        string `json:"port"`
	PostgresDSN string `json:"postgres_dsn,omitempty"`
}

type Status struct {
	Service     string `json:"service"`
	Status      string `json:"status"`
	Environment string `json:"environment"`
	VectorStore string `json:"vector_store"`
}

func LoadConfig() Config {
	return Config{
		Environment: env("YIJIE_ENV", "local"),
		Port:        env("YIJIE_KNOWLEDGE_PORT", "18082"),
		PostgresDSN: os.Getenv("YIJIE_KNOWLEDGE_POSTGRES_DSN"),
	}
}

func NewHandler(config Config) http.Handler {
	status := Status{
		Service:     ServiceName,
		Status:      "ok",
		Environment: config.Environment,
		VectorStore: "postgresql-pgvector-placeholder",
	}

	mux := http.NewServeMux()
	mux.HandleFunc("/healthz", jsonHandler(status))
	mux.HandleFunc("/readyz", jsonHandler(map[string]string{"status": "ready"}))
	mux.HandleFunc("/v1/status", jsonHandler(status))
	return mux
}

func jsonHandler(payload any) http.HandlerFunc {
	return func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		if err := json.NewEncoder(w).Encode(payload); err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
		}
	}
}

func env(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return fallback
}
