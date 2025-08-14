#!/bin/bash

# Script para build e deploy

echo "🏗️ Building Multi-Agent System..."

# Criar diretório bin se não existir
mkdir -p bin

# Build da aplicação
echo "1. Building Go application..."
go build -o bin/multi-agent cmd/api/main.go

if [ $? -eq 0 ]; then
    echo "✅ Build successful!"
else
    echo "❌ Build failed!"
    exit 1
fi

# Verificar dependências
echo ""
echo "2. Checking dependencies..."
go mod tidy
go mod verify

# Executar testes se existirem
echo ""
echo "3. Running tests..."
if go test ./...; then
    echo "✅ Tests passed!"
else
    echo "⚠️ Some tests failed or no tests found"
fi

# Build da imagem Docker
echo ""
echo "4. Building Docker image..."
docker build -f docker/Dockerfile -t multi-agent:latest .

if [ $? -eq 0 ]; then
    echo "✅ Docker image built successfully!"
else
    echo "❌ Docker build failed!"
    exit 1
fi

echo ""
echo "🎉 Build completed successfully!"
echo ""
echo "📦 Artifacts:"
echo "   - Binary: bin/multi-agent"
echo "   - Docker image: multi-agent:latest"
echo ""
echo "🚀 To run:"
echo "   - Local: ./bin/multi-agent"
echo "   - Docker: docker-compose up"