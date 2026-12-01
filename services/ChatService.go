package services

import (
	"fmt"
	"net/http"
	"strings"
	"time"

	"chatbot/api"
	"chatbot/config"

	"github.com/labstack/echo/v4"
)

type ChatService struct {
	config    config.Config
	ollama    *OllamaService
	documents *DocumentService
}

func NewChatService(
	cfg config.Config,
	ollama *OllamaService,
	documents *DocumentService,
) *ChatService {
	return &ChatService{
		config:    cfg,
		ollama:    ollama,
		documents: documents,
	}
}

func (s *ChatService) PostChat(ctx echo.Context) error {
	var chatRequest api.ChatRequest
	if err := ctx.Bind(&chatRequest); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "invalid chat request").SetInternal(err)
	}
	question := strings.TrimSpace(chatRequest.Question)
	if question == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "question must not be empty")
	}

	maxSources := s.config.DefaultMaxSources
	if chatRequest.MaxSources != nil && *chatRequest.MaxSources > 0 {
		maxSources = *chatRequest.MaxSources
	}
	if maxSources > s.config.MaxSources {
		maxSources = s.config.MaxSources
	}

	startedAt := time.Now()
	sources, err := s.documents.Search(ctx, question, maxSources)
	if err != nil {
		return echo.NewHTTPError(http.StatusBadGateway, "document retrieval failed").SetInternal(err)
	}
	messages := make([]api.OllamaMessage, 0, 2)
	if len(sources) > 0 {
		messages = append(messages, api.OllamaMessage{
			Role:    "system",
			Content: buildRAGPrompt(sources),
		})
	}
	messages = append(messages, api.OllamaMessage{
		Role:    "user",
		Content: question,
	})
	stream := false
	response, err := s.ollama.Chat(ctx.Request().Context(), api.OllamaChatRequest{
		Model:    s.ollama.ChatModel(),
		Messages: messages,
		Stream:   &stream,
	})
	if err != nil {
		return echo.NewHTTPError(http.StatusBadGateway, "Ollama chat request failed").SetInternal(err)
	}
	if response.Message == nil {
		return echo.NewHTTPError(http.StatusBadGateway, "Ollama chat response has no message")
	}

	answer := response.Message.Content
	responseTimeMs := int(time.Since(startedAt).Milliseconds())
	return ctx.JSON(http.StatusOK, api.ChatResponse{
		Answer:         &answer,
		ResponseTimeMs: &responseTimeMs,
		Sources:        toAPISources(sources),
	})
}

func buildRAGPrompt(sources []RetrievedChunk) string {
	var prompt strings.Builder
	prompt.WriteString(
		"You are a documentation assistant. Answer using only the supplied reference excerpts. " +
			"If the excerpts do not contain enough information, say so instead of guessing. " +
			"Cite claims with the matching source label, such as [1].\n\n",
	)
	prompt.WriteString("Reference excerpts:\n")
	for i, source := range sources {
		fmt.Fprintf(&prompt, "[%d] %s", i+1, source.FileName)
		if source.Page > 0 {
			fmt.Fprintf(&prompt, ", page %d", source.Page)
		}
		fmt.Fprintf(&prompt, "\n%s\n\n", source.Text)
	}
	return prompt.String()
}

func toAPISources(chunks []RetrievedChunk) *[]api.Source {
	seen := make(map[string]int)
	sources := make([]api.Source, 0, len(chunks))
	for _, chunk := range chunks {
		key := fmt.Sprintf("%s:%s:%d", chunk.DocumentID, chunk.FileName, chunk.Page)
		if index, exists := seen[key]; exists {
			if sources[index].RelevanceScore == nil || chunk.Relevance > *sources[index].RelevanceScore {
				score := chunk.Relevance
				sources[index].RelevanceScore = &score
			}
			continue
		}
		document := chunk.FileName
		score := chunk.Relevance
		source := api.Source{
			Document:       &document,
			RelevanceScore: &score,
		}
		if chunk.Page > 0 {
			page := chunk.Page
			source.Page = &page
		}
		seen[key] = len(sources)
		sources = append(sources, source)
	}
	return &sources
}
