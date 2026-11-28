package services

import (
	"net/http"

	"chatbot/api"

	"github.com/labstack/echo/v4"
)

type DocumentService struct{}

func NewDocumentService() *DocumentService {
	return &DocumentService{}
}

func (s *DocumentService) GetDocuments(
	ctx echo.Context,
) error {
	return ctx.JSON(http.StatusOK, []api.Document{})
}

func (s *DocumentService) PostDocumentsUpload(
	ctx echo.Context,
) error {
	file, err := ctx.FormFile("file")
	if err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "file is required").SetInternal(err)
	}

	documentID := "mock-document"
	message := "Mock upload accepted; the file was not stored."
	return ctx.JSON(http.StatusCreated, api.UploadResponse{
		DocumentId: &documentID,
		FileName:   &file.Filename,
		Message:    &message,
	})
}

func (s *DocumentService) PostDocumentsReindex(
	ctx echo.Context,
) error {
	status := "mock"
	indexedDocuments := 0
	indexedChunks := 0

	return ctx.JSON(http.StatusOK, api.ReindexResponse{
		Status:           &status,
		IndexedDocuments: &indexedDocuments,
		IndexedChunks:    &indexedChunks,
	})
}
