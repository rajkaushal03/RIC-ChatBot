package services

import (
	"net/http"

	"github.com/labstack/echo/v4"
)

type ChatService struct {
}

func NewChatService() *ChatService {
	return &ChatService{}
}

func (s *ChatService) PostChat(
	ctx echo.Context,
) error {
	return ctx.NoContent(http.StatusOK)
}
