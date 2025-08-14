package api

import (
	"net/http"
	"time"
	"multi-agent/pkg/models"
	"multi-agent/internal/orchestrator"

	"github.com/gin-gonic/gin"
)

type Handler struct {
	orchestrator *orchestrator.Orchestrator
}

func NewHandler(orch *orchestrator.Orchestrator) *Handler {
	return &Handler{
		orchestrator: orch,
	}
}

// Health check endpoint
func (h *Handler) HealthCheck(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"status": "healthy",
		"timestamp": time.Now(),
		"service": "multi-agent-api",
	})
}

// MessageHandler processa mensagens dos usuários
func (h *Handler) MessageHandler(c *gin.Context) {
	var req models.MessageRequest
	
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Invalid request format",
			"details": err.Error(),
		})
		return
	}

	// Processar mensagem através do orquestrador
	response, err := h.orchestrator.ProcessMessage(&req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "Failed to process message",
			"details": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, response)
}

// WhatsAppWebhookHandler trata webhooks do WhatsApp
func (h *Handler) WhatsAppWebhookHandler(c *gin.Context) {
	// Verificação do webhook (GET)
	if c.Request.Method == "GET" {
		verifyToken := c.Query("hub.verify_token")
		challenge := c.Query("hub.challenge")
		mode := c.Query("hub.mode")

		// TODO: Validar token de verificação
		if mode == "subscribe" && verifyToken != "" {
			c.String(http.StatusOK, challenge)
			return
		}

		c.Status(http.StatusForbidden)
		return
	}

	// Processar mensagens recebidas (POST)
	var payload map[string]interface{}
	if err := c.ShouldBindJSON(&payload); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Invalid webhook payload",
		})
		return
	}

	// TODO: Processar webhook do WhatsApp
	// Extrair dados da mensagem e converter para MessageRequest
	// Enviar para o orquestrador
	
	c.JSON(http.StatusOK, gin.H{
		"status": "received",
	})
}

// StatusHandler retorna informações sobre o sistema
func (h *Handler) StatusHandler(c *gin.Context) {
	status := h.orchestrator.GetSystemStatus()
	c.JSON(http.StatusOK, status)
}