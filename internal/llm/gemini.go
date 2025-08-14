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

type GeminiClient struct {
	apiKey string
	client *http.Client
}

type GeminiRequest struct {
	Contents []GeminiContent `json:"contents"`
	GenerationConfig GeminiGenerationConfig `json:"generationConfig,omitempty"`
	SafetySettings []GeminiSafetySetting `json:"safetySettings,omitempty"`
}

type GeminiContent struct {
	Parts []GeminiPart `json:"parts"`
	Role  string       `json:"role,omitempty"`
}

type GeminiPart struct {
	Text string `json:"text"`
}

type GeminiGenerationConfig struct {
	Temperature     float64 `json:"temperature,omitempty"`
	TopK           int     `json:"topK,omitempty"`
	TopP           float64 `json:"topP,omitempty"`
	MaxOutputTokens int     `json:"maxOutputTokens,omitempty"`
}

type GeminiSafetySetting struct {
	Category  string `json:"category"`
	Threshold string `json:"threshold"`
}

type GeminiResponse struct {
	Candidates []GeminiCandidate `json:"candidates"`
	PromptFeedback GeminiPromptFeedback `json:"promptFeedback,omitempty"`
}

type GeminiCandidate struct {
	Content GeminiContent `json:"content"`
	FinishReason string `json:"finishReason"`
	Index int `json:"index"`
	SafetyRatings []GeminiSafetyRating `json:"safetyRatings"`
}

type GeminiPromptFeedback struct {
	SafetyRatings []GeminiSafetyRating `json:"safetyRatings"`
}

type GeminiSafetyRating struct {
	Category string `json:"category"`
	Probability string `json:"probability"`
}

// NewGeminiClient cria um novo cliente Gemini
func NewGeminiClient() *GeminiClient {
	apiKey := os.Getenv("GEMINI_API_KEY")
	if apiKey == "" {
		// Cliente sem chave - usado apenas como fallback
		return &GeminiClient{
			client: &http.Client{
				Timeout: 30 * time.Second,
			},
		}
	}

	return &GeminiClient{
		apiKey: apiKey,
		client: &http.Client{
			Timeout: 30 * time.Second,
		},
	}
}

// IsConfigured verifica se o cliente Gemini está configurado
func (c *GeminiClient) IsConfigured() bool {
	return c.apiKey != ""
}

// GenerateText gera texto usando o Gemini
func (c *GeminiClient) GenerateText(prompt string) (string, error) {
	if !c.IsConfigured() {
		return "", fmt.Errorf("gemini api key not configured")
	}

	model := getEnv("GEMINI_MODEL", "gemini-1.5-flash")
	url := fmt.Sprintf("https://generativelanguage.googleapis.com/v1beta/models/%s:generateContent?key=%s", model, c.apiKey)

	request := GeminiRequest{
		Contents: []GeminiContent{
			{
				Parts: []GeminiPart{
					{Text: prompt},
				},
			},
		},
		GenerationConfig: GeminiGenerationConfig{
			Temperature:     0.7,
			TopK:           40,
			TopP:           0.95,
			MaxOutputTokens: 1024,
		},
		SafetySettings: []GeminiSafetySetting{
			{
				Category:  "HARM_CATEGORY_HARASSMENT",
				Threshold: "BLOCK_MEDIUM_AND_ABOVE",
			},
			{
				Category:  "HARM_CATEGORY_HATE_SPEECH",
				Threshold: "BLOCK_MEDIUM_AND_ABOVE",
			},
			{
				Category:  "HARM_CATEGORY_SEXUALLY_EXPLICIT",
				Threshold: "BLOCK_MEDIUM_AND_ABOVE",
			},
			{
				Category:  "HARM_CATEGORY_DANGEROUS_CONTENT",
				Threshold: "BLOCK_MEDIUM_AND_ABOVE",
			},
		},
	}

	jsonData, err := json.Marshal(request)
	if err != nil {
		return "", fmt.Errorf("failed to marshal request: %w", err)
	}

	req, err := http.NewRequest("POST", url, bytes.NewBuffer(jsonData))
	if err != nil {
		return "", fmt.Errorf("failed to create request: %w", err)
	}

	req.Header.Set("Content-Type", "application/json")

	resp, err := c.client.Do(req)
	if err != nil {
		return "", fmt.Errorf("failed to make request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return "", fmt.Errorf("gemini request failed with status %d: %s", resp.StatusCode, body)
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", fmt.Errorf("failed to read response: %w", err)
	}

	var response GeminiResponse
	if err := json.Unmarshal(body, &response); err != nil {
		return "", fmt.Errorf("failed to unmarshal response: %w", err)
	}

	if len(response.Candidates) == 0 || len(response.Candidates[0].Content.Parts) == 0 {
		return "", fmt.Errorf("no response candidates received")
	}

	return response.Candidates[0].Content.Parts[0].Text, nil
}

// ClassifyIntent classifica intenção usando Gemini
func (c *GeminiClient) ClassifyIntent(message string) (map[string]interface{}, error) {
	if !c.IsConfigured() {
		return nil, fmt.Errorf("gemini api key not configured")
	}

	prompt := fmt.Sprintf(`Você é um assistente que classifica intenções de mensagens para um sistema de multi-agente de vendas.

Analise a seguinte mensagem e classifique a intenção do usuário. Responda APENAS em formato JSON válido sem explicações adicionais.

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
    "periodo": "valor_se_houver",
    "vendedor": "nome_se_houver"
  }
}`, message)

	response, err := c.GenerateText(prompt)
	if err != nil {
		return nil, err
	}

	// Tentar extrair JSON da resposta (caso venha com texto extra)
	jsonStart := -1
	jsonEnd := -1
	for i, char := range response {
		if char == '{' && jsonStart == -1 {
			jsonStart = i
		}
		if char == '}' {
			jsonEnd = i + 1
		}
	}

	if jsonStart == -1 || jsonEnd == -1 {
		return nil, fmt.Errorf("no valid JSON found in response: %s", response)
	}

	jsonStr := response[jsonStart:jsonEnd]

	var result map[string]interface{}
	if err := json.Unmarshal([]byte(jsonStr), &result); err != nil {
		return nil, fmt.Errorf("failed to parse intent classification: %w", err)
	}

	return result, nil
}

// HealthCheck verifica se o Gemini está acessível
func (c *GeminiClient) HealthCheck() error {
	if !c.IsConfigured() {
		return fmt.Errorf("gemini api key not configured")
	}

	// Fazer uma requisição simples para verificar conectividade
	_, err := c.GenerateText("Hello")
	if err != nil {
		return fmt.Errorf("gemini health check failed: %w", err)
	}

	return nil
}

// GetModelInfo retorna informações sobre o modelo sendo usado
func (c *GeminiClient) GetModelInfo() map[string]interface{} {
	model := getEnv("GEMINI_MODEL", "gemini-1.5-flash")
	return map[string]interface{}{
		"provider":     "google",
		"model":        model,
		"configured":   c.IsConfigured(),
		"api_endpoint": "generativelanguage.googleapis.com",
	}
}