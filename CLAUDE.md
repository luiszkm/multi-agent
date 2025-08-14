# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## Project Overview

This is a multi-agent AI orchestration system (MVP) built in Go that receives messages from users via chat (WhatsApp, Web, or other channels) and delegates tasks to specialized agents. The system handles business queries like sales reports, lead generation, and customer analytics.

## Architecture Components

### Core Flow
```
[User Chat/Frontend] → [API Gateway - Go] → [Orchestrator Agent - LangChain-Go + LLM] → [Specialized Agents] → [Database/Context] → [Response]
```

### 1. API Gateway (Go + Gin/Fiber)
- **Entry point**: `/message` endpoint
- **Responsibilities**: Authentication, payload normalization, routing to orchestrator
- **Integration**: WhatsApp Cloud API webhook support

### 2. Orchestrator Agent
- **Technology**: LangChain-Go + Ollama (LLaMA 3 8B or Mistral 7B)
- **Function**: Intent classification and entity extraction
- **Fallback Chain**: 
  1. Ollama (primary - local LLM)
  2. Google Gemini (fallback 1)
  3. OpenAI GPT-4 (fallback 2)
  4. Keyword-based classification (last resort)
- **Output format**: JSON with intent and extracted parameters

### 3. Specialized Agents
Each agent implements the interface:
```go
func Execute(params map[string]string) (string, error)
```

**Agent Types**:
- **Sales Agent**: Query sales by period/salesperson/product (PostgreSQL)
- **Leads Agent**: Query leads and funnel status (PostgreSQL) 
- **Reports Agent**: Generate PDF/Excel reports (PostgreSQL + gofpdf/excelize)

### 4. Memory & Context
- **Short-term (Conversation)**: Redis with TTL
- **Long-term (Documents/History)**: Vector database (Qdrant or Milvus) for RAG

### 5. Database Layer
- **Primary**: PostgreSQL with optimized indexes on date/ID columns
- **Key tables**: vendas, leads, funcionarios
- **Performance**: Index columns used for filtering

## Technology Stack

| Layer | Technology |
|-------|------------|
| API | Go + Gin/Fiber |
| AI Orchestration | LangChain-Go |
| LLM Primary | Ollama (LLaMA 3, Mistral) |
| LLM Fallbacks | Google Gemini, OpenAI GPT-4 |
| Database | PostgreSQL |
| Vector DB | Qdrant or Milvus |
| Cache/Memory | Redis |
| Reports | gofpdf, excelize |
| Chat Integration | WhatsApp Cloud API, WebSocket |

## Development Commands

Based on typical Go project structure:

```bash
# Build the application
go build -o bin/multi-agent ./cmd/main.go

# Run tests
go test ./...

# Run with live reload (if using air)
air

# Format code
go fmt ./...

# Lint code (if using golangci-lint)
golangci-lint run

# Start with Docker Compose
docker-compose up -d
```

## Key Implementation Details

### Agent Structure
- Modular design for future parallelism
- Each agent focuses on a specific domain (sales, leads, reports)
- Standardized interface for consistency

### LLM Configuration
- Use 4-bit quantization for RTX 6600 XT VRAM constraints
- Local Ollama service for privacy and performance
- Structured prompts for intent classification

### Database Optimization
- Create indexes on frequently queried columns (dates, IDs)
- Use date functions for period queries: `date_trunc('month', CURRENT_DATE)`
- Optimize for read-heavy workloads

### Performance Considerations
- Redis TTL configuration for conversation context
- Pre-loaded embeddings in vector database
- Modular agent architecture for scaling

## Docker Services
Expected Docker Compose stack:
- Go API service
- PostgreSQL database
- Redis cache
- Qdrant vector database
- Ollama LLM service

## Integration Points
- **WhatsApp Cloud API**: Webhook integration for chat messages
- **WebSocket**: Real-time web chat support
- **RAG Pipeline**: Vector search → context retrieval → LLM augmentation

## Development Notes
- Project is in POC phase - implementation may vary from ADR specifications
- Focus on performance and modularity as outlined in technical requirements
- Maintain Portuguese language support in user-facing components