#!/bin/bash

# Script para configurar e executar testes HTTP

echo "🧪 Configurando testes HTTP para Multi-Agent API..."

# Verificar se a API está rodando
API_URL="http://localhost:8080"
echo "🔍 Verificando se a API está rodando em $API_URL..."

response=$(curl -s -o /dev/null -w "%{http_code}" "$API_URL/api/v1/health" 2>/dev/null)

if [ "$response" != "200" ]; then
    echo "❌ API não está rodando!"
    echo ""
    echo "📋 Para iniciar a API:"
    echo "  1. Desenvolvimento:"
    echo "     make dev        # Inicia infraestrutura" 
    echo "     make run        # Inicia aplicação"
    echo ""
    echo "  2. Docker:"
    echo "     make docker-up  # Inicia tudo"
    echo ""
    exit 1
fi

echo "✅ API está rodando!"

# Verificar status do sistema
echo ""
echo "📊 Status do sistema:"
curl -s "$API_URL/api/v1/status" | jq -r '
  "Orquestrador: " + .orchestrator,
  "Database: " + .database, 
  "Redis: " + .redis,
  "Ollama: " + .ollama,
  "Gemini: " + .gemini,
  "OpenAI: " + .openai,
  "LLM Fallback Chain: " + (.llm_fallback_chain | join(" → "))
' 2>/dev/null || echo "Status response received"

echo ""
echo "🚀 Testes HTTP configurados!"
echo ""
echo "📁 Arquivos criados:"
echo "  - api-tests.http           # Arquivo principal de testes"
echo "  - http-client.env.json     # Configurações de ambiente"
echo ""
echo "💡 Como usar:"
echo ""
echo "  1. VS Code + REST Client:"
echo "     - Instale a extensão 'REST Client'"
echo "     - Abra o arquivo 'api-tests.http'"
echo "     - Clique em 'Send Request' acima de cada teste"
echo ""
echo "  2. IntelliJ IDEA / WebStorm:"
echo "     - Suporte nativo para arquivos .http"
echo "     - Abra 'api-tests.http' e execute os testes"
echo ""
echo "  3. Linha de comando (curl):"
echo "     # Teste básico"
echo "     curl -X POST $API_URL/api/v1/message \\"
echo "       -H 'Content-Type: application/json' \\"
echo "       -d '{\"user_id\": \"test\", \"message\": \"Olá!\", \"channel\": \"curl\"}'"
echo ""
echo "🔧 Ambientes disponíveis:"
echo "  - dev (padrão): localhost:8080"
echo "  - docker: localhost:8080 via Docker"
echo "  - prod: configurar no http-client.env.json"
echo ""
echo "📖 Categorias de teste:"
echo "  ✓ Health checks e status"
echo "  ✓ Consultas de vendas"
echo "  ✓ Consultas de leads" 
echo "  ✓ Geração de relatórios"
echo "  ✓ Cumprimentos e conversas"
echo "  ✓ Testes de contexto"
echo "  ✓ Testes de erro"
echo "  ✓ Webhook do WhatsApp"
echo "  ✓ Testes de performance"
echo "  ✓ Testes de fallback de LLM"
echo ""
echo "🎯 Pronto para testar!"