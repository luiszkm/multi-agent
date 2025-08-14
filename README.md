# Multi-Agent AI System

Sistema de orquestração de agentes de IA para consultas de vendas, leads e geração de relatórios.

## 🚀 Visão Geral

O sistema é um orquestrador de agentes de IA que recebe mensagens de usuários via chat (WhatsApp, Web ou outros canais) e delega tarefas para agentes especializados.

### Funcionalidades

- **Consultas de Vendas**: "Quantas vendas foram feitas este mês?"
- **Consultas de Leads**: "Quantos leads temos esta semana?"
- **Geração de Relatórios**: "Gerar relatório de vendas do trimestre"
- **Integração com WhatsApp**: Webhook para WhatsApp Cloud API
- **Contexto de Conversa**: Memória de curto prazo com Redis
- **RAG (Retrieval-Augmented Generation)**: Banco vetorial com Qdrant
- **LLM Local**: Ollama com LLaMA 3 8B e Mistral 7B
- **LLM Fallback**: Google Gemini e OpenAI GPT-4

## 🏗️ Arquitetura

```
[Usuário no Chat/Frontend]
        ↓
[API Gateway - Go]
        ↓
[Agente Orquestrador - LangChain-Go + LLM]
        ↓
 Identifica intenção + parâmetros
        ↓
Escolhe agente especializado
        ↓
Agente consulta base de dados/contexto
        ↓
Responde ao orquestrador
        ↓
Resposta final enviada ao usuário
```

### Componentes

- **API Gateway**: Go + Gin/Fiber
- **Orquestrador**: Classificação de intenções e roteamento
- **Agentes Especializados**: Vendas, Leads, Relatórios
- **Base de Dados**: PostgreSQL
- **Cache/Contexto**: Redis
- **LLM Local**: Ollama
- **Banco Vetorial**: Qdrant

## 📦 Tecnologias

| Componente | Tecnologia |
|------------|------------|
| Backend | Go 1.21+ |
| Web Framework | Gin |
| Database | PostgreSQL |
| Cache | Redis |
| Vector DB | Qdrant |
| LLM Primary | Ollama (LLaMA 3, Mistral) |
| LLM Fallback | Google Gemini, OpenAI GPT-4 |
| Containers | Docker + Docker Compose |
| PDF Generation | gofpdf |
| Excel Generation | excelize |

## 🚀 Início Rápido

### Pré-requisitos

- Go 1.21+
- Docker & Docker Compose
- Git

### Instalação

1. **Clone o repositório**
   ```bash
   git clone <repository-url>
   cd multi-agent
   ```

2. **Configure variáveis de ambiente**
   ```bash
   cp .env.example .env
   # Edite o arquivo .env conforme necessário
   ```

3. **Inicie o ambiente de desenvolvimento**
   ```bash
   make dev
   # ou
   ./scripts/dev.sh
   ```

4. **Execute a aplicação**
   ```bash
   make run
   # ou
   go run cmd/api/main.go
   ```

### Usando Docker (Produção)

```bash
# Iniciar todos os serviços
make docker-up
# ou
docker-compose up -d

# Parar serviços
make docker-down
```

## 🔧 Desenvolvimento

### Comandos Disponíveis

```bash
make help          # Ver todos os comandos
make dev           # Ambiente de desenvolvimento
make build         # Build da aplicação
make test          # Executar testes
make test-api      # Testar endpoints da API
make test-llms     # Testar sistema de fallback de LLMs
make clean         # Limpar artifacts
make fmt           # Formatar código
```

### Estrutura do Projeto

```
├── cmd/api/                 # Ponto de entrada da aplicação
├── internal/
│   ├── api/                # Handlers HTTP e rotas
│   ├── orchestrator/       # Orquestrador principal
│   ├── agents/            # Agentes especializados
│   ├── database/          # Conexão com PostgreSQL
│   ├── memory/            # Cliente Redis
│   └── llm/               # Integração com LLMs
├── pkg/models/            # Modelos de dados
├── configs/               # Arquivos de configuração
├── migrations/            # Scripts de migração do banco
├── docker/                # Dockerfiles e configs
└── scripts/               # Scripts utilitários
```

## 📊 API Endpoints

### Health Check
```bash
GET /api/v1/health
```

### Status do Sistema
```bash
GET /api/v1/status
```

### Processar Mensagem
```bash
POST /api/v1/message
{
  "user_id": "user123",
  "message": "Quantas vendas este mês?",
  "channel": "web"
}
```

### WhatsApp Webhook
```bash
GET/POST /webhook/whatsapp
```

## 🧪 Testando a API

### Opção 1: Testes Automatizados
```bash
make test-api        # Testa todos os endpoints
make test-llms       # Testa fallbacks de LLM
make setup-http-tests # Info sobre testes HTTP
```

### Opção 2: REST Client (VS Code)
```bash
# 1. Instale a extensão "REST Client" no VS Code
# 2. Abra o arquivo api-tests.http
# 3. Clique em "Send Request" acima de cada teste
# 4. Veja as respostas diretamente no editor
```

### Opção 3: cURL Manual
```bash
# Health check
curl http://localhost:8080/api/v1/health

# Consultar vendas
curl -X POST http://localhost:8080/api/v1/message \
  -H "Content-Type: application/json" \
  -d '{
    "user_id": "test_user",
    "message": "Quantas vendas foram feitas este mês?",
    "channel": "test"
  }'

# Consultar leads
curl -X POST http://localhost:8080/api/v1/message \
  -H "Content-Type: application/json" \
  -d '{
    "user_id": "test_user", 
    "message": "Quantos leads temos esta semana?",
    "channel": "test"
  }'
```

### Arquivo de Testes HTTP

O projeto inclui `api-tests.http` com mais de 30 testes organizados:

📖 **Veja exemplos completos de respostas em [docs/api-examples.md](docs/api-examples.md)**

- ✅ **Health checks** e status do sistema
- 🏪 **Consultas de vendas** (mês, trimestre, vendedor específico)
- 🎯 **Consultas de leads** (semana, status, fonte)
- 📊 **Geração de relatórios** (vendas, leads, performance)
- 💬 **Cumprimentos** e mensagens diversas
- 🔗 **Testes de contexto** de conversa
- ❌ **Testes de erro** e edge cases
- 📱 **Webhook do WhatsApp**
- 🚀 **Testes de performance**
- 🧠 **Testes de fallback** de LLM

## 🤖 Sistema de LLMs e Fallbacks

O sistema utiliza uma estratégia de fallback em cascata para garantir alta disponibilidade:

### 1. **Ollama (Primário)**
- **Modelo**: LLaMA 3 8B ou Mistral 7B
- **Vantagens**: Local, privado, sem custo por uso
- **Uso**: Primeira opção para classificação de intenções

### 2. **Google Gemini (Fallback 1)**  
- **Modelo**: Gemini 1.5 Flash
- **Vantagens**: Rápido, confiável, custo-benefício
- **Uso**: Se Ollama falhar

### 3. **OpenAI GPT-4 (Fallback 2)**
- **Modelo**: GPT-4
- **Vantagens**: Máxima precisão
- **Uso**: Se Gemini falhar

### 4. **Classificação por Palavras-chave (Último Recurso)**
- **Implementação**: Regex e matching de strings
- **Uso**: Se todos os LLMs falharem

### Configuração dos LLMs

```env
# Ollama (Local)
OLLAMA_HOST=localhost
OLLAMA_PORT=11434

# Gemini (Fallback)
GEMINI_API_KEY=your_api_key
GEMINI_MODEL=gemini-1.5-flash

# OpenAI (Fallback)
OPENAI_API_KEY=your_api_key
```

## 🗄️ Banco de Dados

### Schema Principal

- **funcionarios**: Dados dos funcionários
- **vendas**: Registro de vendas
- **leads**: Leads de prospecção

### Dados de Exemplo

O sistema inclui dados de exemplo que são carregados automaticamente:
- Funcionários de diferentes departamentos
- Vendas dos últimos meses
- Leads em diferentes status

## 🤖 Agentes Especializados

### Agente de Vendas
- Consultas por período (mês, trimestre, ano)
- Filtros por vendedor
- Estatísticas de faturamento
- Ranking de vendedores

### Agente de Leads  
- Consultas por período e status
- Distribuição por fonte
- Taxa de conversão
- Performance por responsável

### Agente de Relatórios
- Relatórios de vendas detalhados
- Relatórios de leads
- Exportação em JSON/CSV/PDF
- Dados agregados e detalhados

## 🔧 Configuração

### Variáveis de Ambiente

```env
# Database
DB_HOST=localhost
DB_PORT=5432
DB_USER=postgres
DB_PASSWORD=postgres
DB_NAME=multiagent

# Redis
REDIS_ADDR=localhost:6379
REDIS_TTL=3600

# Ollama
OLLAMA_HOST=localhost
OLLAMA_PORT=11434

# OpenAI (Fallback)
OPENAI_API_KEY=sua_chave_aqui

# Gemini (Fallback)
GEMINI_API_KEY=sua_chave_gemini_aqui
GEMINI_MODEL=gemini-1.5-flash

# WhatsApp
WHATSAPP_VERIFY_TOKEN=token_verificacao
WHATSAPP_ACCESS_TOKEN=token_acesso
```

## 📈 Performance

### Otimizações Implementadas

- **Índices de database** em colunas frequentemente consultadas
- **Pool de conexões** configurado no PostgreSQL
- **Cache Redis** para contexto de conversação
- **Quantização 4-bit** nos modelos LLM
- **Arquitetura modular** para paralelização futura

## 🛡️ Segurança

- Validação de entrada em todos os endpoints
- Sanitização de queries SQL
- Rate limiting (a ser implementado)
- Logs de auditoria
- Isolamento de containers

## 🚀 Deploy

### Produção com Docker

```bash
# Build da imagem
docker build -f docker/Dockerfile -t multi-agent:latest .

# Deploy completo
docker-compose up -d
```

### Monitoramento

- Logs estruturados em JSON
- Health checks em todos os serviços
- Métricas de performance
- Status de cada componente

## 🤝 Contribuição

1. Fork o projeto
2. Crie uma branch para sua feature (`git checkout -b feature/amazing-feature`)
3. Commit suas mudanças (`git commit -m 'Add some amazing feature'`)
4. Push para a branch (`git push origin feature/amazing-feature`)
5. Abra um Pull Request

## 📝 Licença

Este projeto está licenciado sob a MIT License.

## 🆘 Suporte

Para dúvidas ou problemas:

1. Verifique a [documentação](docs/)
2. Consulte os [logs](#logs) do sistema
3. Abra uma issue no repositório

### Logs

```bash
# Ver logs de todos os serviços
make logs

# Logs de um serviço específico
docker logs multiagent-api

# Status do sistema
make status
```

---

**Desenvolvido com ❤️ para automatizar consultas de vendas e leads**