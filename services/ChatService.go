package services

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"time"

	"chatbot/api"

	"github.com/labstack/echo/v4"
)

const ollamaChatURL = "http://prd1721924179.core.capgemini.com:11434/api/chat"

type ChatService struct {
	httpClient *http.Client
}

func NewChatService() *ChatService {
	return &ChatService{
		httpClient: &http.Client{Timeout: 10 * time.Second},
	}
}

func (s *ChatService) PostChat(
	ctx echo.Context,
) error {
	var chatRequest api.ChatRequest
	if err := ctx.Bind(&chatRequest); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "invalid chat request").SetInternal(err)
	}
	if strings.TrimSpace(chatRequest.Question) == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "question must not be empty")
	}

	ollamaRequest := api.OllamaChatRequest{
		Model: "llama3.2",
		Messages: []api.OllamaMessage{
			{Role: "user", Content: chatRequest.Question},
		},
	}
	stream := false
	ollamaRequest.Stream = &stream

	requestBody, err := json.Marshal(ollamaRequest)
	if err != nil {
		return fmt.Errorf("encode Ollama chat request: %w", err)
	}

	request, err := http.NewRequestWithContext(
		ctx.Request().Context(),
		http.MethodPost,
		ollamaChatURL,
		bytes.NewReader(requestBody),
	)
	if err != nil {
		return fmt.Errorf("create Ollama chat request: %w", err)
	}
	request.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)

	startedAt := time.Now()
	response, err := s.httpClient.Do(request)
	if err != nil {
		return echo.NewHTTPError(http.StatusBadGateway, "Ollama chat request failed").SetInternal(err)
	}
	defer response.Body.Close()

	if response.StatusCode < http.StatusOK || response.StatusCode >= http.StatusMultipleChoices {
		return echo.NewHTTPError(
			http.StatusBadGateway,
			fmt.Sprintf("Ollama chat API returned HTTP %d", response.StatusCode),
		)
	}

	var ollamaResponse api.OllamaChatResponse
	if err := json.NewDecoder(response.Body).Decode(&ollamaResponse); err != nil {
		return echo.NewHTTPError(http.StatusBadGateway, "invalid response from Ollama chat API").SetInternal(err)
	}
	if ollamaResponse.Message == nil {
		return echo.NewHTTPError(http.StatusBadGateway, "Ollama chat response has no message")
	}

	answer := ollamaResponse.Message.Content
	responseTimeMs := int(time.Since(startedAt).Milliseconds())
	return ctx.JSON(http.StatusOK, api.ChatResponse{
		Answer:         &answer,
		ResponseTimeMs: &responseTimeMs,
	})
}
