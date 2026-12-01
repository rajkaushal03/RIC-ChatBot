package handlers

import (
	"chatbot/services"

	"github.com/labstack/echo/v4"
)

type OllamaHandler struct {
	ollamaService *services.OllamaService
}

func NewOllamaHandler(ollamaService *services.OllamaService) *OllamaHandler {
	return &OllamaHandler{ollamaService: ollamaService}
}

func (h *OllamaHandler) PostOllamaGenerate(ctx echo.Context) error {
	return h.ollamaService.Proxy(ctx, "/api/generate")
}

func (h *OllamaHandler) PostOllamaChat(ctx echo.Context) error {
	return h.ollamaService.Proxy(ctx, "/api/chat")
}

func (h *OllamaHandler) PostOllamaEmbed(ctx echo.Context) error {
	return h.ollamaService.Proxy(ctx, "/api/embed")
}

func (h *OllamaHandler) GetOllamaTags(ctx echo.Context) error {
	return h.ollamaService.Proxy(ctx, "/api/tags")
}

func (h *OllamaHandler) GetOllamaVersion(ctx echo.Context) error {
	return h.ollamaService.Proxy(ctx, "/api/version")
}
