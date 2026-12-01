package config

import (
	"fmt"
	"net/url"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/joho/godotenv"
)

type Config struct {
	OllamaBaseURL     string
	OllamaChatModel   string
	OllamaEmbedModel  string
	ChromaBaseURL     string
	ChromaTenant      string
	ChromaDatabase    string
	ChromaCollection  string
	UploadDirectory   string
	DocumentIndexFile string
	MaxUploadBytes    int64
	ChunkSize         int
	ChunkOverlap      int
	DefaultMaxSources int
	MaxSources        int
	RequestTimeout    time.Duration
}

func Load() (Config, error) {
	if err := godotenv.Load(); err != nil && !os.IsNotExist(err) {
		return Config{}, fmt.Errorf("load .env: %w", err)
	}

	cfg := Config{
		OllamaBaseURL:     envOrDefault("OLLAMA_BASE_URL", "http://172.19.24.156:11434"),
		OllamaChatModel:   envOrDefault("OLLAMA_CHAT_MODEL", "qwen2.5:3b"),
		OllamaEmbedModel:  envOrDefault("OLLAMA_EMBED_MODEL", "nomic-embed-text"),
		ChromaBaseURL:     envOrDefault("CHROMA_BASE_URL", "http://172.19.24.156:8000"),
		ChromaTenant:      envOrDefault("CHROMA_TENANT", "default_tenant"),
		ChromaDatabase:    envOrDefault("CHROMA_DATABASE", "default_database"),
		ChromaCollection:  envOrDefault("CHROMA_COLLECTION", "ric_documentation"),
		UploadDirectory:   envOrDefault("UPLOAD_DIRECTORY", "./data/uploads"),
		DocumentIndexFile: envOrDefault("DOCUMENT_INDEX_FILE", "./data/documents.json"),
		ChunkSize:         1000,
		ChunkOverlap:      150,
		DefaultMaxSources: 3,
		MaxSources:        10,
		RequestTimeout:    120 * time.Second,
	}

	var err error
	if cfg.MaxUploadBytes, err = envInt64("MAX_UPLOAD_BYTES", 20<<20); err != nil {
		return Config{}, err
	}
	if cfg.ChunkSize, err = envInt("CHUNK_SIZE", cfg.ChunkSize); err != nil {
		return Config{}, err
	}
	if cfg.ChunkOverlap, err = envInt("CHUNK_OVERLAP", cfg.ChunkOverlap); err != nil {
		return Config{}, err
	}
	if cfg.DefaultMaxSources, err = envInt("DEFAULT_MAX_SOURCES", cfg.DefaultMaxSources); err != nil {
		return Config{}, err
	}
	if cfg.MaxSources, err = envInt("MAX_SOURCES", cfg.MaxSources); err != nil {
		return Config{}, err
	}
	if cfg.RequestTimeout, err = envDuration("REQUEST_TIMEOUT", cfg.RequestTimeout); err != nil {
		return Config{}, err
	}
	if cfg.MaxUploadBytes <= 0 {
		return Config{}, fmt.Errorf("MAX_UPLOAD_BYTES must be greater than zero")
	}
	if cfg.ChunkSize <= 0 || cfg.ChunkOverlap < 0 || cfg.ChunkOverlap >= cfg.ChunkSize {
		return Config{}, fmt.Errorf("CHUNK_OVERLAP must be non-negative and smaller than CHUNK_SIZE")
	}
	if cfg.DefaultMaxSources < 1 || cfg.MaxSources < cfg.DefaultMaxSources {
		return Config{}, fmt.Errorf("MAX_SOURCES must be at least DEFAULT_MAX_SOURCES, and both must be positive")
	}
	if err := validateBaseURL("OLLAMA_BASE_URL", cfg.OllamaBaseURL); err != nil {
		return Config{}, err
	}
	if err := validateBaseURL("CHROMA_BASE_URL", cfg.ChromaBaseURL); err != nil {
		return Config{}, err
	}
	if strings.TrimSpace(cfg.OllamaChatModel) == "" || strings.TrimSpace(cfg.OllamaEmbedModel) == "" {
		return Config{}, fmt.Errorf("OLLAMA_CHAT_MODEL and OLLAMA_EMBED_MODEL must not be empty")
	}
	return cfg, nil
}

func envOrDefault(key, fallback string) string {
	if value, ok := os.LookupEnv(key); ok && strings.TrimSpace(value) != "" {
		return strings.TrimSpace(value)
	}
	return fallback
}

func envInt(key string, fallback int) (int, error) {
	value, ok := os.LookupEnv(key)
	if !ok {
		return fallback, nil
	}
	parsed, err := strconv.Atoi(strings.TrimSpace(value))
	if err != nil {
		return 0, fmt.Errorf("%s must be an integer: %w", key, err)
	}
	return parsed, nil
}

func envInt64(key string, fallback int64) (int64, error) {
	value, ok := os.LookupEnv(key)
	if !ok {
		return fallback, nil
	}
	parsed, err := strconv.ParseInt(strings.TrimSpace(value), 10, 64)
	if err != nil {
		return 0, fmt.Errorf("%s must be an integer: %w", key, err)
	}
	return parsed, nil
}

func envDuration(key string, fallback time.Duration) (time.Duration, error) {
	value, ok := os.LookupEnv(key)
	if !ok {
		return fallback, nil
	}
	parsed, err := time.ParseDuration(strings.TrimSpace(value))
	if err != nil {
		return 0, fmt.Errorf("%s must be a duration such as 30s or 2m: %w", key, err)
	}
	if parsed <= 0 {
		return 0, fmt.Errorf("%s must be greater than zero", key)
	}
	return parsed, nil
}

func validateBaseURL(key, value string) error {
	parsed, err := url.ParseRequestURI(value)
	if err != nil || parsed.Host == "" || (parsed.Scheme != "http" && parsed.Scheme != "https") {
		return fmt.Errorf("%s must be an absolute http(s) URL", key)
	}
	return nil
}
