#!/bin/bash

# Script para testar a API

echo "🧪 Testando API Multi-Agent..."

API_URL="http://localhost:8080"

# Verificar se a API está rodando
echo "1. Testando health check..."
response=$(curl -s -o /dev/null -w "%{http_code}" "$API_URL/api/v1/health")
if [ "$response" = "200" ]; then
    echo "✅ Health check OK"
else
    echo "❌ Health check falhou (código: $response)"
    exit 1
fi

# Testar status do sistema
echo ""
echo "2. Testando status do sistema..."
curl -s -X GET "$API_URL/api/v1/status" | jq '.' || echo "Status response received"

# Testar consulta de vendas
echo ""
echo "3. Testando consulta de vendas..."
curl -s -X POST "$API_URL/api/v1/message" \
    -H "Content-Type: application/json" \
    -d '{
        "user_id": "test_user_1",
        "message": "Quantas vendas foram feitas este mês?",
        "channel": "test"
    }' | jq '.' || echo "Sales query response received"

# Testar consulta de leads
echo ""
echo "4. Testando consulta de leads..."
curl -s -X POST "$API_URL/api/v1/message" \
    -H "Content-Type: application/json" \
    -d '{
        "user_id": "test_user_1",
        "message": "Quantos leads temos esta semana?",
        "channel": "test"
    }' | jq '.' || echo "Leads query response received"

# Testar geração de relatório
echo ""
echo "5. Testando geração de relatório..."
curl -s -X POST "$API_URL/api/v1/message" \
    -H "Content-Type: application/json" \
    -d '{
        "user_id": "test_user_1",
        "message": "Gerar relatório de vendas do mês",
        "channel": "test"
    }' | jq '.' || echo "Report generation response received"

# Testar cumprimento
echo ""
echo "6. Testando cumprimento..."
curl -s -X POST "$API_URL/api/v1/message" \
    -H "Content-Type: application/json" \
    -d '{
        "user_id": "test_user_2",
        "message": "Olá!",
        "channel": "test"
    }' | jq '.' || echo "Greeting response received"

echo ""
echo "✅ Testes concluídos!"