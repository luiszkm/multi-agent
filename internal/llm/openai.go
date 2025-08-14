package llm

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"time"
)

type OpenAIClient struct {
	apiKey string
	client *http.Client
}

type OpenAIRequest struct {
	Model       string    `json:"model"`
	Messages    []Message `json:"messages"`
	Temperature float64   `json:"temperature"`
	MaxTokens   int       `json:"max_tokens,omitempty"`
}

type Message struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

type OpenAIResponse struct {
	ID      string   `json:"id"`
	Object  string   `json:"object"`
	Created int64    `json:"created"`
	Model   string   `json:"model"`
	Choices []Choice `json:"choices"`
	Usage   Usage    `json:"usage"`
}

type Choice struct {
	Index        int     `json:"index"`
	Message      Message `json:"message"`
	FinishReason string  `json:"finish_reason"`
}

type Usage struct {
	PromptTokens     int `json:"prompt_tokens"`
	CompletionTokens int `json:"completion_tokens"`
	TotalTokens      int `json:"total_tokens"`
}

// NewOpenAIClient cria um novo cliente OpenAI
func NewOpenAIClient() *OpenAIClient {
	apiKey := os.Getenv("OPENAI_API_KEY")
	if apiKey == "" {
		// Cliente sem chave - usado apenas como fallback
		return &OpenAIClient{
			client: &http.Client{
				Timeout: 30 * time.Second,
			},
		}
	}

	return &OpenAIClient{
		apiKey: apiKey,
		client: &http.Client{
			Timeout: 30 * time.Second,
		},
	}
}

// IsConfigured verifica se o cliente OpenAI está configurado
func (c *OpenAIClient) IsConfigured() bool {
	return c.apiKey != ""
}

// ClassifyIntent classifica intenção usando GPT-4 como fallback
func (c *OpenAIClient) ClassifyIntent(message string) (map[string]interface{}, error) {
	if !c.IsConfigured() {
		return nil, fmt.Errorf("openai api key not configured")
	}

	request := OpenAIRequest{
		Model: "gpt-4",
		Messages: []Message{
			{
				Role: "system",
				Content: `Você é um assistente que classifica intenções de mensagens para um sistema de multi-agente de vendas.

Classifique a mensagem em uma das seguintes intenções:
- consultar_vendas: Consultas sobre vendas, faturamento, performance
- consultar_leads: Consultas sobre leads, prospecção, funil
- gerar_relatorio: Solicitações de relatórios, exports
- cumprimento: Saudações, cumprimentos
- outros: Outras mensagens

Responda APENAS em formato JSON:
{
  "intent": "nome_da_intencao",
  "confidence": 0.95,
  "entities": {
    "periodo": "valor_se_houver",
    "vendedor": "nome_se_houver"
  }
}`,
			},
			{
				Role:    "user",
				Content: message,
			},
		},
		Temperature: 0.3,
		MaxTokens:   200,
	}

	jsonData, err := json.Marshal(request)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal request: %w", err)
	}

	req, err := http.NewRequest("POST", "https://api.openai.com/v1/chat/completions", bytes.NewBuffer(jsonData))
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+c.apiKey)

	resp, err := c.client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("failed to make request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("openai request failed with status %d: %s", resp.StatusCode, body)
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read response: %w", err)
	}

	var response OpenAIResponse
	if err := json.Unmarshal(body, &response); err != nil {
		return nil, fmt.Errorf("failed to unmarshal response: %w", err)
	}

	if len(response.Choices) == 0 {
		return nil, fmt.Errorf("no response choices received")
	}

	var result map[string]interface{}
	if err := json.Unmarshal([]byte(response.Choices[0].Message.Content), &result); err != nil {
		return nil, fmt.Errorf("failed to parse intent classification: %w", err)
	}

	return result, nil
}