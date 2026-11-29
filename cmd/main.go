package main

import (
	"log"

	"chatbot/api"
	"chatbot/handlers"
	"chatbot/services"

	"github.com/labstack/echo/v4"
)

func main() {
	e := echo.New()
	e.File("/", "frontend/index.html")
	e.Static("/assets", "frontend")

	systemService := services.NewSystemService()
	chatService := services.NewChatService()
	documentService := services.NewDocumentService()

	documentationHandler := handlers.NewDocumentationHandler(
		systemService,
		chatService,
		documentService,
	)
	ollamaHandler := handlers.NewOllamaHandler(
		services.NewOllamaService(),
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
