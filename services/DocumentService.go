package services

import (
	"net/http"

	"github.com/labstack/echo/v4"
)

type DocumentService struct {
}

func NewDocumentService() *DocumentService {
	return &DocumentService{}
}

func (s *DocumentService) GetDocuments(
	ctx echo.Context,
) error {
	return ctx.NoContent(http.StatusOK)
}

func (s *DocumentService) PostDocumentsUpload(
	ctx echo.Context,
) error {
	return ctx.NoContent(http.StatusCreated)
}

func (s *DocumentService) PostDocumentsReindex(
	ctx echo.Context,
) error {
	return ctx.NoContent(http.StatusOK)
}
