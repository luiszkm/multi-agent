📄 Documentação Técnica – MVP Multiagente IA
Versão: 1.0
Linguagem Backend: Go (Golang)
Foco: Performance, modularidade, escalabilidade.

1. Visão Geral
O sistema é um orquestrador de agentes de IA que recebe mensagens de usuários via chat (WhatsApp, Web ou outro canal) e delega tarefas a agentes especializados.
O objetivo é permitir consultas como:

"Quantas vendas meus funcionários fizeram este mês?"

"Gerar relatório de leads da semana"

"Listar os clientes que mais compraram no último trimestre"

2. Arquitetura Geral
Fluxo de Alto Nível
csharp
Copiar
Editar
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
3. Componentes do Sistema
3.1 API Gateway
Função: Receber mensagens e entregar ao orquestrador.

Tecnologia:

Go + Gin ou Fiber.

Endpoint /message para entrada.

Webhook para WhatsApp Cloud API (opcional).

Responsabilidades:

Autenticar requisições.

Normalizar payload de entrada.

Encaminhar para o orquestrador.

3.2 Orquestrador
Função:

Interpretar a intenção do usuário (Intent Classification).

Extrair parâmetros (Entity Extraction).

Decidir qual agente especializado acionar.

Tecnologia:

LangChain-Go para pipelines.

Ollama para LLM local (LLaMA 3 8B ou Mistral 7B).

Fallback: API GPT-4 para casos de baixa confiança.

Fluxo:

Recebe texto do usuário.

Envia ao LLM para análise.

Recebe tags como:

json
Copiar
Editar
{
  "intent": "consultar_vendas",
  "periodo": "mes_atual"
}
Roteia para o agente correspondente.

3.3 Agentes Especializados
Cada agente é independente e focado em uma área.

Agente	Função	Fonte de Dados	Observações
Agente Vendas	Consultar vendas por período, vendedor, produto	PostgreSQL	Otimizar índices
Agente Leads	Consultar leads e status	PostgreSQL	Pode incluir funil de vendas
Agente Relatórios	Gerar PDF/Excel com dados agregados	PostgreSQL + gofpdf/excelize	Pode usar templates

Implementação:
Cada agente será um módulo Go exportando uma função:

go
Copiar
Editar
func Execute(params map[string]string) (string, error)
3.4 Memória & Contexto
Curto Prazo (Conversação) → Redis

Armazena últimas N interações do usuário.

Longo Prazo (Documentos, histórico) → Banco vetorial (Qdrant ou Milvus)

Para RAG (Retrieval-Augmented Generation).

Uso no fluxo:

Pergunta é interpretada.

Se precisar de contexto, busca no vetorial.

Envia documentos relevantes junto à query para o LLM.

3.5 Banco de Dados
PostgreSQL

Tabelas:

vendas

leads

funcionarios

Criar índices em colunas usadas para filtro (datas, IDs).

Exemplo query:

sql
Copiar
Editar
SELECT COUNT(*) 
FROM vendas 
WHERE data >= date_trunc('month', CURRENT_DATE);
3.6 LLM Local
Ollama

Modelos:

llama3:8b → Orquestração e compreensão.

mistral:7b → Consultas com RAG.

Rodar como serviço local na máquina/servidor.

4. Fluxo de Exemplo
Pergunta: "Quantas vendas este mês?"

Usuário envia pergunta pelo chat.

API Gateway recebe e envia ao Orquestrador.

Orquestrador envia texto para o LLM com prompt de classificação.

LLM retorna:

json
Copiar
Editar
{
  "intent": "consultar_vendas",
  "periodo": "mes_atual"
}
Orquestrador chama Agente Vendas passando periodo=mes_atual.

Agente Vendas executa SQL no PostgreSQL.

Resultado: 127 vendas.

Orquestrador formata resposta: "Este mês foram realizadas 127 vendas."

API Gateway envia resposta ao chat.

5. Tecnologias Sugeridas
Camada	Tecnologia
API	Go + Gin/Fiber
Orquestração IA	LangChain-Go
LLM Local	Ollama (LLaMA 3, Mistral)
Banco de Dados	PostgreSQL
Vetorial	Qdrant ou Milvus
Cache/Memória Curta	Redis
Relatórios	gofpdf, excelize
Integração Chat	WhatsApp Cloud API ou WebSocket

6. Considerações de Performance
Usar quantização nos modelos (4-bit) para caber na VRAM da RTX 6600 XT.

Configurar Redis com TTL baixo para contexto curto.

Pré-carregar embeddings no banco vetorial.

Criar índices no PostgreSQL para evitar full scans.

Modularizar agentes para paralelismo futuro.

7. Próximos Passos
Criar repositório no GitHub.

Subir Docker Compose com:

API Go

PostgreSQL

Redis

Qdrant

Ollama

Implementar Orquestrador no LangChain-Go.

Criar Agentes especializados.

Conectar chat (WhatsApp/Web).