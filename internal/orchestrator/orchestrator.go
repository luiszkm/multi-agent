package orchestrator

import (
	"database/sql"
	"fmt"
	"log"
	"strings"
	"time"
	"multi-agent/pkg/models"
	"multi-agent/internal/llm"
	"multi-agent/internal/agents"
	"multi-agent/internal/memory"
)

type Orchestrator struct {
	db          *sql.DB
	ollamaClient *llm.OllamaClient
	openaiClient *llm.OpenAIClient
	geminiClient *llm.GeminiClient
	redisClient  *memory.RedisClient
	salesAgent   *agents.SalesAgent
	leadsAgent   *agents.LeadsAgent
	reportsAgent *agents.ReportsAgent
}

// NewOrchestrator cria uma nova instância do orquestrador
func NewOrchestrator(db *sql.DB) (*Orchestrator, error) {
	// Inicializar clientes LLM
	ollamaClient := llm.NewOllamaClient()
	openaiClient := llm.NewOpenAIClient()
	geminiClient := llm.NewGeminiClient()

	// Inicializar cliente Redis
	redisClient, err := memory.NewRedisClient()
	if err != nil {
		log.Printf("Warning: Failed to initialize Redis client: %v", err)
		// Continue sem Redis se falhar
	}

	// Inicializar agentes especializados
	salesAgent := agents.NewSalesAgent(db)
	leadsAgent := agents.NewLeadsAgent(db)
	reportsAgent := agents.NewReportsAgent(db)

	return &Orchestrator{
		db:           db,
		ollamaClient: ollamaClient,
		openaiClient: openaiClient,
		geminiClient: geminiClient,
		redisClient:  redisClient,
		salesAgent:   salesAgent,
		leadsAgent:   leadsAgent,
		reportsAgent: reportsAgent,
	}, nil
}

// ProcessMessage processa uma mensagem do usuário
func (o *Orchestrator) ProcessMessage(req *models.MessageRequest) (*models.MessageResponse, error) {
	log.Printf("Processing message from user %s: %s", req.UserID, req.Message)

	// 0. Gerenciar contexto de conversa se Redis estiver disponível
	if o.redisClient != nil {
		userMessage := models.Message{
			Role:      "user",
			Content:   req.Message,
			Timestamp: time.Now(),
		}
		if err := o.redisClient.AddMessage(req.UserID, userMessage); err != nil {
			log.Printf("Warning: Failed to save user message to context: %v", err)
		}
	}

	// 1. Classificar intenção
	intent, err := o.classifyIntent(req.Message)
	if err != nil {
		return nil, fmt.Errorf("failed to classify intent: %w", err)
	}

	log.Printf("Intent classified: %v", intent)

	// 2. Extrair parâmetros da classificação
	intentName, _ := intent["intent"].(string)
	confidence, _ := intent["confidence"].(float64)
	entities, _ := intent["entities"].(map[string]interface{})

	// 3. Verificar confiança da classificação
	if confidence < 0.6 {
		return &models.MessageResponse{
			Message: "Desculpe, não entendi sua solicitação. Pode reformular?",
			Intent:  intentName,
		}, nil
	}

	// 4. Preparar requisição para o agente
	agentReq := &models.AgentRequest{
		Intent:     intentName,
		Parameters: make(map[string]string),
	}

	// Converter entities para strings
	for key, value := range entities {
		if str, ok := value.(string); ok && str != "" {
			agentReq.Parameters[key] = str
		}
	}

	// 5. Rotear para o agente apropriado
	response, err := o.routeToAgent(agentReq)
	if err != nil {
		return nil, fmt.Errorf("failed to route to agent: %w", err)
	}

	// 6. Salvar resposta no contexto se Redis estiver disponível
	messageResponse := &models.MessageResponse{
		Message:  response.Message,
		Intent:   intentName,
		Data:     response.Data,
		Metadata: map[string]string{
			"confidence": fmt.Sprintf("%.2f", confidence),
			"agent":      o.getAgentName(intentName),
		},
	}

	if o.redisClient != nil {
		assistantMessage := models.Message{
			Role:      "assistant",
			Content:   response.Message,
			Intent:    intentName,
			Timestamp: time.Now(),
		}
		if err := o.redisClient.AddMessage(req.UserID, assistantMessage); err != nil {
			log.Printf("Warning: Failed to save assistant message to context: %v", err)
		}
		
		// Atualizar última intenção
		if err := o.redisClient.UpdateLastIntent(req.UserID, intentName); err != nil {
			log.Printf("Warning: Failed to update last intent: %v", err)
		}
	}

	return messageResponse, nil
}

// classifyIntent classifica a intenção da mensagem com múltiplos fallbacks
func (o *Orchestrator) classifyIntent(message string) (map[string]interface{}, error) {
	var result map[string]interface{}
	var err error

	// 1. Tentar primeiro com Ollama (LLM local)
	result, err = o.ollamaClient.ClassifyIntent(message)
	if err != nil {
		log.Printf("Ollama classification failed: %v", err)
	} else {
		log.Printf("Intent classified using Ollama")
		return result, nil
	}

	// 2. Fallback para Gemini se configurado
	if o.geminiClient.IsConfigured() {
		log.Printf("Trying Gemini fallback...")
		result, err = o.geminiClient.ClassifyIntent(message)
		if err != nil {
			log.Printf("Gemini classification failed: %v", err)
		} else {
			log.Printf("Intent classified using Gemini")
			return result, nil
		}
	}

	// 3. Fallback para OpenAI se configurado
	if o.openaiClient.IsConfigured() {
		log.Printf("Trying OpenAI fallback...")
		result, err = o.openaiClient.ClassifyIntent(message)
		if err != nil {
			log.Printf("OpenAI classification failed: %v", err)
		} else {
			log.Printf("Intent classified using OpenAI")
			return result, nil
		}
	}

	// 4. Último recurso: classificação baseada em palavras-chave
	log.Printf("All LLM providers failed, using keyword-based classification")
	return o.defaultClassification(message), nil
}

// defaultClassification fornece classificação básica baseada em palavras-chave
func (o *Orchestrator) defaultClassification(message string) map[string]interface{} {
	message = strings.ToLower(message)
	
	// Palavras-chave para vendas
	if strings.Contains(message, "venda") || strings.Contains(message, "vendeu") || 
	   strings.Contains(message, "faturamento") || strings.Contains(message, "receita") {
		return map[string]interface{}{
			"intent":     "consultar_vendas",
			"confidence": 0.7,
			"entities":   map[string]interface{}{},
		}
	}
	
	// Palavras-chave para leads
	if strings.Contains(message, "lead") || strings.Contains(message, "cliente") || 
	   strings.Contains(message, "prospec") {
		return map[string]interface{}{
			"intent":     "consultar_leads",
			"confidence": 0.7,
			"entities":   map[string]interface{}{},
		}
	}
	
	// Palavras-chave para relatórios
	if strings.Contains(message, "relatório") || strings.Contains(message, "relatorio") || 
	   strings.Contains(message, "export") || strings.Contains(message, "planilha") {
		return map[string]interface{}{
			"intent":     "gerar_relatorio",
			"confidence": 0.7,
			"entities":   map[string]interface{}{},
		}
	}
	
	// Cumprimentos
	if strings.Contains(message, "oi") || strings.Contains(message, "olá") || 
	   strings.Contains(message, "bom dia") || strings.Contains(message, "boa tarde") {
		return map[string]interface{}{
			"intent":     "cumprimento",
			"confidence": 0.8,
			"entities":   map[string]interface{}{},
		}
	}
	
	// Default
	return map[string]interface{}{
		"intent":     "outros",
		"confidence": 0.5,
		"entities":   map[string]interface{}{},
	}
}

// routeToAgent roteia a requisição para o agente apropriado
func (o *Orchestrator) routeToAgent(req *models.AgentRequest) (*models.AgentResponse, error) {
	switch req.Intent {
	case "consultar_vendas":
		return o.salesAgent.Execute(req.Parameters)
	case "consultar_leads":
		return o.leadsAgent.Execute(req.Parameters)
	case "gerar_relatorio":
		return o.reportsAgent.Execute(req.Parameters)
	case "cumprimento":
		return &models.AgentResponse{
			Success: true,
			Message: "Olá! Sou seu assistente de vendas. Como posso ajudá-lo hoje?",
		}, nil
	default:
		return &models.AgentResponse{
			Success: true,
			Message: "Posso ajudá-lo com consultas de vendas, leads ou geração de relatórios. O que você gostaria de saber?",
		}, nil
	}
}

// getAgentName retorna o nome do agente baseado na intenção
func (o *Orchestrator) getAgentName(intent string) string {
	switch intent {
	case "consultar_vendas":
		return "sales-agent"
	case "consultar_leads":
		return "leads-agent"
	case "gerar_relatorio":
		return "reports-agent"
	default:
		return "orchestrator"
	}
}

// GetSystemStatus retorna o status do sistema
func (o *Orchestrator) GetSystemStatus() map[string]interface{} {
	status := map[string]interface{}{
		"orchestrator": "healthy",
		"database":     "unknown",
		"redis":        "unknown",
		"ollama":       "unknown",
		"gemini":       "unknown",
		"openai":       "unknown",
	}

	// Verificar database
	if err := o.db.Ping(); err != nil {
		status["database"] = "error: " + err.Error()
	} else {
		status["database"] = "healthy"
	}

	// Verificar Redis
	if o.redisClient != nil {
		if err := o.redisClient.HealthCheck(); err != nil {
			status["redis"] = "error: " + err.Error()
		} else {
			status["redis"] = "healthy"
			// Adicionar estatísticas do Redis
			if stats, err := o.redisClient.GetStats(); err == nil {
				status["redis_stats"] = stats
			}
		}
	} else {
		status["redis"] = "not configured"
	}

	// Verificar Ollama
	if err := o.ollamaClient.HealthCheck(); err != nil {
		status["ollama"] = "error: " + err.Error()
	} else {
		status["ollama"] = "healthy"
	}

	// Verificar Gemini
	if o.geminiClient.IsConfigured() {
		status["gemini"] = "configured"
		status["gemini_info"] = o.geminiClient.GetModelInfo()
		// Note: Health check for Gemini pode consumir quota, então não fazemos sempre
	} else {
		status["gemini"] = "not configured"
	}

	// Verificar OpenAI
	if o.openaiClient.IsConfigured() {
		status["openai"] = "configured"
	} else {
		status["openai"] = "not configured"
	}

	// Informações sobre fallback chain
	fallbackChain := []string{"ollama"}
	if o.geminiClient.IsConfigured() {
		fallbackChain = append(fallbackChain, "gemini")
	}
	if o.openaiClient.IsConfigured() {
		fallbackChain = append(fallbackChain, "openai")
	}
	fallbackChain = append(fallbackChain, "keyword-based")
	
	status["llm_fallback_chain"] = fallbackChain

	return status
}