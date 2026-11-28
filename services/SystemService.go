package services

import (
	"net/http"

	"github.com/labstack/echo/v4"
)

type SystemService struct {
}

func NewSystemService() *SystemService {
	return &SystemService{}
}

func (s *SystemService) GetHealth(
	ctx echo.Context,
) error {
	return ctx.NoContent(http.StatusOK)
}

func (s *SystemService) GetInfo(
	ctx echo.Context,
) error {
	return ctx.NoContent(http.StatusOK)
}
