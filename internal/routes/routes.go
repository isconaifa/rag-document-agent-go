package routes

import (
	"database/sql"
	"legal-rag-agent/internal/handlers"
	"legal-rag-agent/internal/repository"
	"legal-rag-agent/internal/service"

	"github.com/gin-gonic/gin"
)

func SetupRouter(db *sql.DB) *gin.Engine {
	r := gin.Default()

	// 1. Instanciamos as camadas
	docRepo := repository.NewDocumentRepository(db)
	docService := service.NewDocumentService(docRepo)
	docHandler := handlers.NewDocumentHandler(docService)
	chatHandler := handlers.NewChatHandler(docService)

	// 2. Rotas
	r.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{"status": "online"})
	})

	r.POST("/ingest", docHandler.UploadDocument)
	r.POST("/ask", chatHandler.Ask)

	return r
}
