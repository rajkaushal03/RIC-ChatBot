package services

import (
	"context"
	"net/http"
	"time"

	"chatbot/api"
	"chatbot/config"

	"github.com/labstack/echo/v4"
)

type SystemService struct {
	config *config.Config
	ollama *OllamaService
	chroma *ChromaService
}

func NewSystemService(cfg config.Config, ollama *OllamaService, chroma *ChromaService) *SystemService {
	return &SystemService{
		config: &cfg,
		ollama: ollama,
		chroma: chroma,
	}
}

func (s *SystemService) GetHealth(ctx echo.Context) error {
	probeContext, cancel := context.WithTimeout(ctx.Request().Context(), 3*time.Second)
	defer cancel()

	ollamaStatus := "up"
	if err := s.ollama.Healthy(probeContext); err != nil {
		ollamaStatus = "down"
	}
	vectorStoreStatus := "up"
	if err := s.chroma.Healthy(probeContext); err != nil {
		vectorStoreStatus = "down"
	}
	status := "UP"
	if ollamaStatus != "up" || vectorStoreStatus != "up" {
		status = "DEGRADED"
	}
	return ctx.JSON(http.StatusOK, api.HealthResponse{
		Status:      &status,
		Ollama:      &ollamaStatus,
		VectorStore: &vectorStoreStatus,
	})
}

func (s *SystemService) GetInfo(ctx echo.Context) error {
	application := "Non-RT RIC Documentation Copilot"
	version := "0.0.1"
	model := s.config.OllamaChatModel
	embeddingModel := s.config.OllamaEmbedModel
	return ctx.JSON(http.StatusOK, api.SystemInfo{
		Application:    &application,
		Version:        &version,
		Model:          &model,
		EmbeddingModel: &embeddingModel,
	})
}
