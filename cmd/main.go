package main

import (
	"log"
	"net/http"

	"chatbot/api"
	"chatbot/config"
	"chatbot/handlers"
	"chatbot/services"

	"github.com/labstack/echo/v4"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("load configuration: %v", err)
	}
	httpClient := &http.Client{Timeout: cfg.RequestTimeout}
	ollamaService := services.NewOllamaService(cfg, httpClient)
	chromaService := services.NewChromaService(cfg, httpClient)
	documentService, err := services.NewDocumentService(cfg, ollamaService, chromaService)
	if err != nil {
		log.Fatalf("initialize document service: %v", err)
	}

	e := echo.New()
	e.File("/", "frontend/index.html")
	e.Static("/assets", "frontend")

	systemService := services.NewSystemService(cfg, ollamaService, chromaService)
	chatService := services.NewChatService(cfg, ollamaService, documentService)

	documentationHandler := handlers.NewDocumentationHandler(
		systemService,
		chatService,
		documentService,
	)
	ollamaHandler := handlers.NewOllamaHandler(
		ollamaService,
	)

	combinedHandler := struct {
		*handlers.DocumentationHandler
		*handlers.OllamaHandler
	}{
		DocumentationHandler: documentationHandler,
		OllamaHandler:        ollamaHandler,
	}

	api.RegisterHandlersWithBaseURL(
		e,
		combinedHandler,
		"/api/v1",
	)

	log.Fatal(
		e.Start(":8080"),
	)
}
