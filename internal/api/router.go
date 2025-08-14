package api

import (
	"multi-agent/internal/orchestrator"

	"github.com/gin-gonic/gin"
)

// SetupRouter configura todas as rotas da API
func SetupRouter(orch *orchestrator.Orchestrator) *gin.Engine {
	// Configurar modo do Gin
	gin.SetMode(gin.ReleaseMode)
	
	router := gin.New()
	
	// Middlewares globais
	router.Use(LoggingMiddleware())
	router.Use(RecoveryMiddleware())
	router.Use(CORSMiddleware())
	
	// Criar handler
	handler := NewHandler(orch)
	
	// Rotas públicas
	public := router.Group("/api/v1")
	{
		// Health check
		public.GET("/health", handler.HealthCheck)
		public.GET("/status", handler.StatusHandler)
	}
	
	// Rotas da API principal
	api := router.Group("/api/v1")
	api.Use(AuthMiddleware()) // Adicionar autenticação quando necessário
	{
		// Endpoint principal para mensagens
		api.POST("/message", handler.MessageHandler)
	}
	
	// Webhooks (sem autenticação por enquanto)
	webhooks := router.Group("/webhook")
	{
		// WhatsApp webhook
		webhooks.GET("/whatsapp", handler.WhatsAppWebhookHandler)
		webhooks.POST("/whatsapp", handler.WhatsAppWebhookHandler)
	}
	
	return router
}