package services

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"

	"chatbot/api"
	"chatbot/config"

	"github.com/labstack/echo/v4"
)

type OllamaService struct {
	baseURL    string
	chatModel  string
	embedModel string
	client     *http.Client
}

func NewOllamaService(cfg config.Config, client *http.Client) *OllamaService {
	return &OllamaService{
		baseURL:    strings.TrimRight(cfg.OllamaBaseURL, "/"),
		chatModel:  cfg.OllamaChatModel,
		embedModel: cfg.OllamaEmbedModel,
		client:     client,
	}
}

func (s *OllamaService) ChatModel() string {
	return s.chatModel
}

func (s *OllamaService) EmbedModel() string {
	return s.embedModel
}

func (s *OllamaService) Healthy(ctx context.Context) error {
	return s.requestJSON(ctx, http.MethodGet, "/api/tags", nil, nil)
}

func (s *OllamaService) Chat(
	ctx context.Context,
	request api.OllamaChatRequest,
) (api.OllamaChatResponse, error) {
	var response api.OllamaChatResponse
	err := s.requestJSON(ctx, http.MethodPost, "/api/chat", request, &response)
	if err != nil {
		return api.OllamaChatResponse{}, err
	}
	return response, nil
}

func (s *OllamaService) Embeddings(ctx context.Context, texts []string) ([][]float32, error) {
	var response struct {
		Embeddings [][]float32 `json:"embeddings"`
	}
	request := struct {
		Model string   `json:"model"`
		Input []string `json:"input"`
	}{
		Model: s.embedModel,
		Input: texts,
	}
	if err := s.requestJSON(ctx, http.MethodPost, "/api/embed", request, &response); err != nil {
		return nil, err
	}
	if len(response.Embeddings) != len(texts) {
		return nil, fmt.Errorf(
			"Ollama returned %d embeddings for %d inputs",
			len(response.Embeddings),
			len(texts),
		)
	}
	for i, embedding := range response.Embeddings {
		if len(embedding) == 0 {
			return nil, fmt.Errorf("Ollama returned an empty embedding at index %d", i)
		}
	}
	return response.Embeddings, nil
}

func (s *OllamaService) Proxy(ctx echo.Context, endpoint string) error {
	request, err := http.NewRequestWithContext(
		ctx.Request().Context(),
		ctx.Request().Method,
		s.baseURL+endpoint,
		ctx.Request().Body,
	)
	if err != nil {
		return fmt.Errorf("create Ollama proxy request: %w", err)
	}
	if contentType := ctx.Request().Header.Get(echo.HeaderContentType); contentType != "" {
		request.Header.Set(echo.HeaderContentType, contentType)
	}
	response, err := s.client.Do(request)
	if err != nil {
		return echo.NewHTTPError(http.StatusBadGateway, "Ollama request failed").SetInternal(err)
	}
	defer response.Body.Close()
	if contentType := response.Header.Get(echo.HeaderContentType); contentType != "" {
		ctx.Response().Header().Set(echo.HeaderContentType, contentType)
	}
	ctx.Response().WriteHeader(response.StatusCode)
	if _, err := io.Copy(ctx.Response(), response.Body); err != nil {
		return fmt.Errorf("forward Ollama response: %w", err)
	}
	return nil
}

func (s *OllamaService) requestJSON(
	ctx context.Context,
	method string,
	endpoint string,
	body any,
	result any,
) error {
	var requestBody io.Reader
	if body != nil {
		encoded, err := json.Marshal(body)
		if err != nil {
			return fmt.Errorf("encode Ollama request: %w", err)
		}
		requestBody = bytes.NewReader(encoded)
	}
	request, err := http.NewRequestWithContext(ctx, method, s.baseURL+endpoint, requestBody)
	if err != nil {
		return fmt.Errorf("create Ollama request: %w", err)
	}
	if body != nil {
		request.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	}
	response, err := s.client.Do(request)
	if err != nil {
		return fmt.Errorf("Ollama request failed: %w", err)
	}
	defer response.Body.Close()
	responseBytes, err := io.ReadAll(io.LimitReader(response.Body, 4<<20))
	if err != nil {
		return fmt.Errorf("read Ollama response: %w", err)
	}
	if response.StatusCode < http.StatusOK || response.StatusCode >= http.StatusMultipleChoices {
		return fmt.Errorf("Ollama returned HTTP %d: %s", response.StatusCode, strings.TrimSpace(string(responseBytes)))
	}
	if result != nil {
		if err := json.Unmarshal(responseBytes, result); err != nil {
			return fmt.Errorf("decode Ollama response: %w", err)
		}
	}
	return nil
}
