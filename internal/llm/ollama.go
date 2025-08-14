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

type OllamaClient struct {
	baseURL string
	client  *http.Client
}

type OllamaRequest struct {
	Model  string `json:"model"`
	Prompt string `json:"prompt"`
	Stream bool   `json:"stream"`
	Options map[string]interface{} `json:"options,omitempty"`
}

type OllamaResponse struct {
	Model      string    `json:"model"`
	CreatedAt  time.Time `json:"created_at"`
	Response   string    `json:"response"`
	Done       bool      `json:"done"`
	Context    []int     `json:"context,omitempty"`
	TotalDuration int64  `json:"total_duration,omitempty"`
	LoadDuration  int64  `json:"load_duration,omitempty"`
	PromptEvalCount int  `json:"prompt_eval_count,omitempty"`
	PromptEvalDuration int64 `json:"prompt_eval_duration,omitempty"`
	EvalCount     int    `json:"eval_count,omitempty"`
	EvalDuration  int64  `json:"eval_duration,omitempty"`
}

// NewOllamaClient cria um novo cliente Ollama
func NewOllamaClient() *OllamaClient {
	host := getEnv("OLLAMA_HOST", "localhost")
	port := getEnv("OLLAMA_PORT", "11434")
	baseURL := fmt.Sprintf("http://%s:%s", host, port)

	return &OllamaClient{
		baseURL: baseURL,
		client: &http.Client{
			Timeout: 60 * time.Second,
		},
	}
}

// GenerateText gera texto usando o modelo Ollama especificado
func (c *OllamaClient) GenerateText(model, prompt string) (string, error) {
	request := OllamaRequest{
		Model:  model,
		Prompt: prompt,
		Stream: false,
		Options: map[string]interface{}{
			"temperature": 0.7,
			"top_p":      0.9,
		},
	}

	jsonData, err := json.Marshal(request)
	if err != nil {
		return "", fmt.Errorf("failed to marshal request: %w", err)
	}

	resp, err := c.client.Post(
		c.baseURL+"/api/generate",
		"application/json",
		bytes.NewBuffer(jsonData),
	)
	if err != nil {
		return "", fmt.Errorf("failed to make request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return "", fmt.Errorf("ollama request failed with status %d: %s", resp.StatusCode, body)
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", fmt.Errorf("failed to read response: %w", err)
	}

	var response OllamaResponse
	if err := json.Unmarshal(body, &response); err != nil {
		return "", fmt.Errorf("failed to unmarshal response: %w", err)
	}

	return response.Response, nil
}

// ClassifyIntent classifica a intenção de uma mensagem
func (c *OllamaClient) ClassifyIntent(message string) (map[string]interface{}, error) {
	prompt := fmt.Sprintf(`Analise a seguinte mensagem e classifique a intenção do usuário. Responda APENAS em formato JSON válido sem explicações adicionais.

Intenções possíveis:
- consultar_vendas: Para consultas sobre vendas, faturamento, performance de vendedores
- consultar_leads: Para consultas sobre leads, prospecção, funil de vendas
- gerar_relatorio: Para solicitações de relatórios, exports, dashboards
- cumprimento: Para saudações, cumprimentos
- outros: Para outras mensagens

Mensagem: "%s"

Responda no formato:
{
  "intent": "nome_da_intencao",
  "confidence": 0.95,
  "entities": {
    "periodo": "mes_atual",
    "vendedor": "nome_do_vendedor"
  }
}`, message)

	response, err := c.GenerateText("llama3:8b", prompt)
	if err != nil {
		return nil, err
	}

	var result map[string]interface{}
	if err := json.Unmarshal([]byte(response), &result); err != nil {
		return nil, fmt.Errorf("failed to parse intent classification: %w", err)
	}

	return result, nil
}

// HealthCheck verifica se o Ollama está funcionando
func (c *OllamaClient) HealthCheck() error {
	resp, err := c.client.Get(c.baseURL + "/api/tags")
	if err != nil {
		return fmt.Errorf("ollama health check failed: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("ollama returned status %d", resp.StatusCode)
	}

	return nil
}

func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}