package handlers

import (
	"chatbot/services"

	"github.com/labstack/echo/v4"
)

type DocumentationHandler struct {
	systemService   *services.SystemService
	chatService     *services.ChatService
	documentService *services.DocumentService
}

func NewDocumentationHandler(
	systemService *services.SystemService,
	chatService *services.ChatService,
	documentService *services.DocumentService,
) *DocumentationHandler {
	return &DocumentationHandler{
		systemService:   systemService,
		chatService:     chatService,
		documentService: documentService,
	}
}

// GET /health
func (h *DocumentationHandler) GetHealth(
	ctx echo.Context,
) error {
	return h.systemService.GetHealth(ctx)
}

// GET /info
func (h *DocumentationHandler) GetInfo(
	ctx echo.Context,
) error {
	return h.systemService.GetInfo(ctx)
}

// POST /chat
func (h *DocumentationHandler) PostChat(
	ctx echo.Context,
) error {
	return h.chatService.PostChat(ctx)
}

// GET /documents
func (h *DocumentationHandler) GetDocuments(
	ctx echo.Context,
) error {
	return h.documentService.GetDocuments(ctx)
}

// DELETE /documents/{documentId}
func (h *DocumentationHandler) DeleteDocument(
	ctx echo.Context,
	documentId string,
) error {
	return h.documentService.DeleteDocument(ctx, documentId)
}

// POST /documents/upload
func (h *DocumentationHandler) PostDocumentsUpload(
	ctx echo.Context,
) error {
	return h.documentService.PostDocumentsUpload(ctx)
}

// POST /documents/reindex
func (h *DocumentationHandler) PostDocumentsReindex(
	ctx echo.Context,
) error {
	return h.documentService.PostDocumentsReindex(ctx)
}
