package services

import (
	"net/http"

	"chatbot/api"

	"github.com/labstack/echo/v4"
)

type SystemService struct{}

func NewSystemService() *SystemService {
	return &SystemService{}
}

func (s *SystemService) GetHealth(
	ctx echo.Context,
) error {
	status := "UP"
	ollama := "mock"
	vectorStore := "not_configured"

	return ctx.JSON(http.StatusOK, api.HealthResponse{
		Status:      &status,
		Ollama:      &ollama,
		VectorStore: &vectorStore,
	})
}

func (s *SystemService) GetInfo(
	ctx echo.Context,
) error {
	application := "Non-RT RIC Documentation Copilot"
	version := "0.0.1"
	model := "llama3.2"
	embeddingModel := "nomic-embed-text"

	return ctx.JSON(http.StatusOK, api.SystemInfo{
		Application:    &application,
		Version:        &version,
		Model:          &model,
		EmbeddingModel: &embeddingModel,
	})
}
