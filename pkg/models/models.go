package models

import (
	"time"
)

// Funcionario representa um funcionário da empresa
type Funcionario struct {
	ID             int       `json:"id" db:"id"`
	Nome           string    `json:"nome" db:"nome"`
	Email          string    `json:"email" db:"email"`
	Cargo          string    `json:"cargo" db:"cargo"`
	Departamento   string    `json:"departamento" db:"departamento"`
	DataContratacao time.Time `json:"data_contratacao" db:"data_contratacao"`
	Ativo          bool      `json:"ativo" db:"ativo"`
	CreatedAt      time.Time `json:"created_at" db:"created_at"`
	UpdatedAt      time.Time `json:"updated_at" db:"updated_at"`
}

// Venda representa uma venda realizada
type Venda struct {
	ID           int       `json:"id" db:"id"`
	FuncionarioID int      `json:"funcionario_id" db:"funcionario_id"`
	Produto      string    `json:"produto" db:"produto"`
	Valor        float64   `json:"valor" db:"valor"`
	Quantidade   int       `json:"quantidade" db:"quantidade"`
	Data         time.Time `json:"data" db:"data"`
	Status       string    `json:"status" db:"status"`
	Observacoes  string    `json:"observacoes" db:"observacoes"`
	CreatedAt    time.Time `json:"created_at" db:"created_at"`
	UpdatedAt    time.Time `json:"updated_at" db:"updated_at"`
	
	// Relacionamento
	Funcionario  *Funcionario `json:"funcionario,omitempty"`
}

// Lead representa um lead de vendas
type Lead struct {
	ID             int       `json:"id" db:"id"`
	Nome           string    `json:"nome" db:"nome"`
	Email          string    `json:"email" db:"email"`
	Telefone       string    `json:"telefone" db:"telefone"`
	Empresa        string    `json:"empresa" db:"empresa"`
	Fonte          string    `json:"fonte" db:"fonte"`
	Status         string    `json:"status" db:"status"`
	ResponsavelID  *int      `json:"responsavel_id" db:"responsavel_id"`
	ValorEstimado  *float64  `json:"valor_estimado" db:"valor_estimado"`
	DataContato    time.Time `json:"data_contato" db:"data_contato"`
	DataFechamento *time.Time `json:"data_fechamento" db:"data_fechamento"`
	Observacoes    string    `json:"observacoes" db:"observacoes"`
	CreatedAt      time.Time `json:"created_at" db:"created_at"`
	UpdatedAt      time.Time `json:"updated_at" db:"updated_at"`
	
	// Relacionamento
	Responsavel    *Funcionario `json:"responsavel,omitempty"`
}

// MessageRequest representa uma mensagem de entrada do usuário
type MessageRequest struct {
	UserID    string            `json:"user_id" binding:"required"`
	Message   string            `json:"message" binding:"required"`
	Channel   string            `json:"channel"` // whatsapp, web, etc.
	Metadata  map[string]string `json:"metadata,omitempty"`
}

// MessageResponse representa a resposta do sistema
type MessageResponse struct {
	Message   string            `json:"message"`
	Intent    string            `json:"intent,omitempty"`
	Data      interface{}       `json:"data,omitempty"`
	Metadata  map[string]string `json:"metadata,omitempty"`
}

// IntentClassification representa a classificação de intenção
type IntentClassification struct {
	Intent     string            `json:"intent"`
	Confidence float64          `json:"confidence"`
	Entities   map[string]string `json:"entities"`
}

// ConversationContext representa o contexto de uma conversa
type ConversationContext struct {
	UserID     string    `json:"user_id"`
	Messages   []Message `json:"messages"`
	LastIntent string    `json:"last_intent"`
	CreatedAt  time.Time `json:"created_at"`
	UpdatedAt  time.Time `json:"updated_at"`
}

// Message representa uma mensagem na conversa
type Message struct {
	Role      string    `json:"role"` // user, assistant, system
	Content   string    `json:"content"`
	Intent    string    `json:"intent,omitempty"`
	Timestamp time.Time `json:"timestamp"`
}

// AgentRequest representa uma requisição para um agente especializado
type AgentRequest struct {
	Intent     string            `json:"intent"`
	Parameters map[string]string `json:"parameters"`
	Context    *ConversationContext `json:"context,omitempty"`
}

// AgentResponse representa a resposta de um agente
type AgentResponse struct {
	Success bool        `json:"success"`
	Message string      `json:"message"`
	Data    interface{} `json:"data,omitempty"`
	Error   string      `json:"error,omitempty"`
}