#!/bin/bash

# Script para desenvolvimento local

echo "🚀 Iniciando ambiente de desenvolvimento..."

# Verificar se Docker está rodando
if ! docker info >/dev/null 2>&1; then
    echo "❌ Docker não está rodando. Inicie o Docker e tente novamente."
    exit 1
fi

# Subir apenas a infraestrutura (sem a aplicação)
echo "📦 Subindo infraestrutura..."
docker-compose -f docker/docker-compose.dev.yml up -d

# Esperar serviços ficarem prontos
echo "⏳ Aguardando serviços ficarem prontos..."
sleep 10

# Verificar se PostgreSQL está pronto
echo "🔍 Verificando PostgreSQL..."
until docker exec multiagent-postgres-dev pg_isready -U postgres >/dev/null 2>&1; do
    echo "Aguardando PostgreSQL..."
    sleep 2
done

# Verificar se Redis está pronto
echo "🔍 Verificando Redis..."
until docker exec multiagent-redis-dev redis-cli ping >/dev/null 2>&1; do
    echo "Aguardando Redis..."
    sleep 2
done

echo "✅ Infraestrutura pronta!"
echo ""
echo "🎯 Para rodar a aplicação localmente:"
echo "   go run cmd/api/main.go"
echo ""
echo "🌐 Endpoints disponíveis:"
echo "   - API: http://localhost:8080"
echo "   - Health: http://localhost:8080/api/v1/health"
echo "   - Status: http://localhost:8080/api/v1/status"
echo ""
echo "🗃️ Bancos de dados:"
echo "   - PostgreSQL: localhost:5432"
echo "   - Redis: localhost:6379"
echo "   - Qdrant: localhost:6333"
echo "   - Ollama: localhost:11434"
echo ""
echo "🛑 Para parar a infraestrutura:"
echo "   docker-compose -f docker/docker-compose.dev.yml down"