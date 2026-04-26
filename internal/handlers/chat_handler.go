package handlers

import (
	"legal-rag-agent/internal/service"
	"net/http"

	"github.com/gin-gonic/gin"
)

type ChatHandler struct {
	Service *service.DocumentService
}

func NewChatHandler(service *service.DocumentService) *ChatHandler {
	return &ChatHandler{Service: service}
}

func (h *ChatHandler) Ask(c *gin.Context) {
	var body struct {
		Question string `json:"question"`
	}
	if err := c.ShouldBindJSON(&body); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	answer, err := h.Service.AnswerQuestion(body.Question)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"answer": answer})
}
