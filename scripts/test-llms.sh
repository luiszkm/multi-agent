#!/bin/bash

# Script para testar diferentes configurações de LLM

echo "🧠 Testando sistema de LLMs com fallbacks..."

API_URL="http://localhost:8080"

# Função para testar uma mensagem específica
test_message() {
    local message="$1"
    local description="$2"
    
    echo ""
    echo "📝 Testando: $description"
    echo "Mensagem: '$message'"
    
    response=$(curl -s -X POST "$API_URL/api/v1/message" \
        -H "Content-Type: application/json" \
        -d "{
            \"user_id\": \"test_llm_user\",
            \"message\": \"$message\",
            \"channel\": \"test\"
        }")
    
    echo "Resposta:"
    echo "$response" | jq '.' 2>/dev/null || echo "$response"
    echo "----------------------------------------"
}

# Verificar se a API está rodando
echo "🔍 Verificando se a API está rodando..."
response=$(curl -s -o /dev/null -w "%{http_code}" "$API_URL/api/v1/health")
if [ "$response" != "200" ]; then
    echo "❌ API não está rodando. Inicie a API primeiro."
    echo "Execute: make run"
    exit 1
fi

# Verificar status dos LLMs
echo ""
echo "📊 Status dos LLMs:"
curl -s -X GET "$API_URL/api/v1/status" | jq '.llm_fallback_chain, .ollama, .gemini, .openai' 2>/dev/null || echo "Status response received"

# Testar diferentes tipos de consultas
test_message "Quantas vendas foram feitas este mês?" "Consulta de vendas"
test_message "Quantos leads novos temos esta semana?" "Consulta de leads"
test_message "Gerar relatório de vendas do trimestre" "Geração de relatório"
test_message "Olá, bom dia!" "Cumprimento"
test_message "Como está o clima hoje?" "Mensagem fora do escopo"

# Testar consultas mais complexas
test_message "Quero saber o desempenho do João Silva nas vendas deste mês" "Consulta específica por vendedor"
test_message "Preciso de um relatório em Excel com todos os leads perdidos" "Relatório específico"
test_message "Quais produtos mais vendidos no último trimestre?" "Consulta de produtos"

echo ""
echo "🎯 Teste de fallback de LLMs completado!"
echo ""
echo "📋 Para verificar qual LLM foi usado, consulte os logs do servidor:"
echo "   docker logs multiagent-api"
echo "   ou observe a saída do console se rodando localmente"
echo ""
echo "🔧 Configurações de LLM:"
echo "   - Ollama: Primeiro a ser tentado (local)"
echo "   - Gemini: Fallback 1 (se configurado)"  
echo "   - OpenAI: Fallback 2 (se configurado)"
echo "   - Keywords: Último recurso"