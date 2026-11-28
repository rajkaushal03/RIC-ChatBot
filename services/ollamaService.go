package services

import (
	"embed"
	"fmt"
)

//go:embed data/*.json
var ollamaMockResponses embed.FS

type OllamaService struct{}

func NewOllamaService() *OllamaService {
	return &OllamaService{}
}

func (s *OllamaService) Response(name string) ([]byte, error) {
	response, err := ollamaMockResponses.ReadFile("data/" + name + ".json")
	if err != nil {
		return nil, fmt.Errorf("read Ollama mock response %q: %w", name, err)
	}
	return response, nil
}
