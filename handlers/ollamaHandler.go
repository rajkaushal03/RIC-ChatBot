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
	return h.sendMockResponse(ctx, "generate")
}

func (h *OllamaHandler) PostOllamaChat(ctx echo.Context) error {
	return h.sendMockResponse(ctx, "chat")
}

func (h *OllamaHandler) PostOllamaEmbed(ctx echo.Context) error {
	return h.sendMockResponse(ctx, "embed")
}

func (h *OllamaHandler) GetOllamaTags(ctx echo.Context) error {
	return h.sendMockResponse(ctx, "tags")
}

func (h *OllamaHandler) GetOllamaVersion(ctx echo.Context) error {
	return h.sendMockResponse(ctx, "version")
}

func (h *OllamaHandler) sendMockResponse(ctx echo.Context, name string) error {
	response, err := h.ollamaService.Response(name)
	if err != nil {
		return err
	}
	return ctx.Blob(200, echo.MIMEApplicationJSON, response)
}
