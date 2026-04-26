package handlers

import (
	"legal-rag-agent/internal/service"
	"net/http"

	"github.com/gin-gonic/gin"
)

type DocumentHandler struct {
	Service *service.DocumentService
}

func NewDocumentHandler(s *service.DocumentService) *DocumentHandler {
	return &DocumentHandler{Service: s}
}

func (h *DocumentHandler) UploadDocument(c *gin.Context) {
	// Pega o arquivo (se existir)
	file, _ := c.FormFile("pdf")

	// Pega a URL (se existir)
	urlSite := c.PostForm("url")

	// Passa a "batata quente" para o Service resolver
	resultado, err := h.Service.ProcessDocument(file, urlSite)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Responde com sucesso
	c.JSON(http.StatusOK, gin.H{
		"message": resultado,
	})
}
