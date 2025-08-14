# API Response Examples

Exemplos de respostas da API Multi-Agent System.

## Health Check

**Request:**
```http
GET /api/v1/health
```

**Response:**
```json
{
  "status": "healthy",
  "timestamp": "2025-08-12T10:30:00Z",
  "service": "multi-agent-api"
}
```

## System Status

**Request:**
```http
GET /api/v1/status
```

**Response:**
```json
{
  "orchestrator": "healthy",
  "database": "healthy",
  "redis": "healthy",
  "ollama": "healthy",
  "gemini": "configured",
  "gemini_info": {
    "provider": "google",
    "model": "gemini-1.5-flash",
    "configured": true,
    "api_endpoint": "generativelanguage.googleapis.com"
  },
  "openai": "configured",
  "llm_fallback_chain": ["ollama", "gemini", "openai", "keyword-based"],
  "redis_stats": {
    "active_conversations": 5,
    "ttl_seconds": 3600
  }
}
```

## Sales Query

**Request:**
```http
POST /api/v1/message
Content-Type: application/json

{
  "user_id": "user123",
  "message": "Quantas vendas foram feitas este mês?",
  "channel": "web"
}
```

**Response:**
```json
{
  "message": "Foram realizadas 5 vendas neste mês, com faturamento total de R$ 23500.00 e ticket médio de R$ 4700.00. Total de 3 vendedores ativos no período.\n\nRanking dos vendedores:\n1. Maria Santos - R$ 15000.00\n2. João Silva - R$ 6500.00\n3. Pedro Oliveira - R$ 2000.00",
  "intent": "consultar_vendas",
  "data": {
    "total_vendas": 5,
    "faturamento": 23500.00,
    "ticket_medio": 4700.00,
    "vendedores_ativos": 3,
    "periodo": "neste mês",
    "ranking_vendedores": [
      {
        "nome": "Maria Santos",
        "vendas": 1,
        "faturamento": 15000.00
      },
      {
        "nome": "João Silva",
        "vendas": 2,
        "faturamento": 6500.00
      },
      {
        "nome": "Pedro Oliveira",
        "vendas": 2,
        "faturamento": 2000.00
      }
    ]
  },
  "metadata": {
    "confidence": "0.95",
    "agent": "sales-agent"
  }
}
```

## Leads Query

**Request:**
```http
POST /api/v1/message
Content-Type: application/json

{
  "user_id": "user123",
  "message": "Quantos leads temos esta semana?",
  "channel": "web"
}
```

**Response:**
```json
{
  "message": "Total de 3 leads nesta semana. Distribuição: 3 novos, 0 em contato, 0 qualificados, 0 com proposta, 0 fechados, 0 perdidos.\nValor total estimado: R$ 33000.00 (média: R$ 11000.00 por lead).\nTaxa de conversão: 0.0%\n\nLeads por fonte:\n• WhatsApp: 1 leads\n• Site: 1 leads\n• Indicação: 1 leads",
  "intent": "consultar_leads",
  "data": {
    "total_leads": 3,
    "novos": 3,
    "em_contato": 0,
    "qualificados": 0,
    "com_proposta": 0,
    "fechados": 0,
    "perdidos": 0,
    "valor_total_estimado": 33000.00,
    "valor_medio_estimado": 11000.00,
    "periodo": "nesta semana",
    "leads_por_fonte": [
      {
        "fonte": "WhatsApp",
        "quantidade": 1,
        "valor_total": 9000.00
      },
      {
        "fonte": "Site",
        "quantidade": 1,
        "valor_total": 11000.00
      },
      {
        "fonte": "Indicação",
        "quantidade": 1,
        "valor_total": 13000.00
      }
    ]
  },
  "metadata": {
    "confidence": "0.92",
    "agent": "leads-agent"
  }
}
```

## Reports Generation

**Request:**
```http
POST /api/v1/message
Content-Type: application/json

{
  "user_id": "user123",
  "message": "Gerar relatório de vendas do mês",
  "channel": "web"
}
```

**Response:**
```json
{
  "message": "Relatório de vendas do mês gerado com sucesso!\n\nResumo executivo:\n• Total de vendas: 5\n• Faturamento total: R$ 23500.00\n• Ticket médio geral: R$ 4700.00\n• Vendedores ativos: 3\n\nDetalhes por vendedor:\n1. Maria Santos - 1 vendas (R$ 15000.00)\n2. João Silva - 2 vendas (R$ 6500.00)\n3. Pedro Oliveira - 2 vendas (R$ 2000.00)",
  "intent": "gerar_relatorio",
  "data": {
    "tipo": "vendas",
    "periodo": "do mês",
    "formato": "",
    "total_vendas": 5,
    "faturamento_total": 23500.00,
    "vendedores_count": 3,
    "dados": [
      {
        "vendedor": "Maria Santos",
        "departamento": "Vendas",
        "total_vendas": 1,
        "faturamento": 15000.00,
        "ticket_medio": 15000.00,
        "primeira_venda": "03/08/2025",
        "ultima_venda": "03/08/2025",
        "produtos": "Software CRM Empresarial"
      }
    ],
    "gerado_em": "12/08/2025 10:30:45"
  },
  "metadata": {
    "confidence": "0.88",
    "agent": "reports-agent"
  }
}
```

## Greeting

**Request:**
```http
POST /api/v1/message
Content-Type: application/json

{
  "user_id": "user123",
  "message": "Olá!",
  "channel": "web"
}
```

**Response:**
```json
{
  "message": "Olá! Sou seu assistente de vendas. Como posso ajudá-lo hoje?",
  "intent": "cumprimento",
  "metadata": {
    "confidence": "0.95",
    "agent": "orchestrator"
  }
}
```

## Error Response

**Request:**
```http
POST /api/v1/message
Content-Type: application/json

{
  "user_id": "",
  "message": "Test"
}
```

**Response:**
```json
{
  "error": "Invalid request format",
  "details": "Key: 'MessageRequest.UserID' Error:Tag: 'required' Tag: 'required'"
}
```

## WhatsApp Webhook Verification

**Request:**
```http
GET /webhook/whatsapp?hub.verify_token=your_token&hub.challenge=challenge_string&hub.mode=subscribe
```

**Response:**
```
challenge_string
```

## LLM Fallback Logs

Ao processar mensagens, você verá logs como:

```
2025/08/12 10:30:00 Processing message from user user123: Quantas vendas este mês?
2025/08/12 10:30:00 Intent classified using Ollama
2025/08/12 10:30:00 Intent classified: map[confidence:0.95 entities:map[periodo:mes_atual] intent:consultar_vendas]
```

Ou quando há fallback:

```
2025/08/12 10:30:00 Processing message from user user123: Quantas vendas este mês?
2025/08/12 10:30:00 Ollama classification failed: connection refused
2025/08/12 10:30:00 Trying Gemini fallback...
2025/08/12 10:30:00 Intent classified using Gemini
2025/08/12 10:30:00 Intent classified: map[confidence:0.92 entities:map[periodo:mes_atual] intent:consultar_vendas]
```