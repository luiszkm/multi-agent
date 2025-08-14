package agents

import (
	"database/sql"
	"fmt"
	"multi-agent/pkg/models"
)

type SalesAgent struct {
	db *sql.DB
}

// NewSalesAgent cria uma nova instância do agente de vendas
func NewSalesAgent(db *sql.DB) *SalesAgent {
	return &SalesAgent{
		db: db,
	}
}

// Execute executa uma consulta de vendas
func (s *SalesAgent) Execute(params map[string]string) (*models.AgentResponse, error) {
	periodo := params["periodo"]
	vendedor := params["vendedor"]
	
	// Determinar período baseado no parâmetro
	var query string
	var args []interface{}
	var whereClause string
	var timeDescription string
	
	switch periodo {
	case "mes_atual", "este_mes", "mês", "mes":
		whereClause = "WHERE DATE_TRUNC('month', v.data) = DATE_TRUNC('month', CURRENT_DATE)"
		timeDescription = "neste mês"
	case "mes_passado", "mês_passado", "ultimo_mes":
		whereClause = "WHERE DATE_TRUNC('month', v.data) = DATE_TRUNC('month', CURRENT_DATE - INTERVAL '1 month')"
		timeDescription = "no mês passado"
	case "trimestre", "trimestre_atual":
		whereClause = "WHERE DATE_TRUNC('quarter', v.data) = DATE_TRUNC('quarter', CURRENT_DATE)"
		timeDescription = "neste trimestre"
	case "ano", "ano_atual":
		whereClause = "WHERE DATE_TRUNC('year', v.data) = DATE_TRUNC('year', CURRENT_DATE)"
		timeDescription = "neste ano"
	default:
		// Período padrão: mês atual
		whereClause = "WHERE DATE_TRUNC('month', v.data) = DATE_TRUNC('month', CURRENT_DATE)"
		timeDescription = "neste mês"
	}
	
	// Adicionar filtro por vendedor se especificado
	if vendedor != "" {
		whereClause += " AND f.nome ILIKE $1"
		args = append(args, "%"+vendedor+"%")
		timeDescription += fmt.Sprintf(" para o vendedor %s", vendedor)
	}
	
	// Query para estatísticas de vendas
	query = fmt.Sprintf(`
		SELECT 
			COUNT(*) as total_vendas,
			COALESCE(SUM(v.valor), 0) as faturamento_total,
			COALESCE(AVG(v.valor), 0) as ticket_medio,
			COUNT(DISTINCT v.funcionario_id) as vendedores_ativos
		FROM vendas v
		LEFT JOIN funcionarios f ON v.funcionario_id = f.id
		%s
	`, whereClause)
	
	var totalVendas int
	var faturamentoTotal float64
	var ticketMedio float64
	var vendedoresAtivos int
	
	err := s.db.QueryRow(query, args...).Scan(
		&totalVendas, 
		&faturamentoTotal, 
		&ticketMedio, 
		&vendedoresAtivos,
	)
	if err != nil {
		return nil, fmt.Errorf("failed to query sales data: %w", err)
	}
	
	// Query para ranking de vendedores se não há filtro específico
	var topVendedores []map[string]interface{}
	if vendedor == "" {
		rankingQuery := fmt.Sprintf(`
			SELECT 
				f.nome,
				COUNT(*) as vendas,
				SUM(v.valor) as faturamento
			FROM vendas v
			JOIN funcionarios f ON v.funcionario_id = f.id
			%s
			GROUP BY f.id, f.nome
			ORDER BY faturamento DESC
			LIMIT 5
		`, whereClause)
		
		rows, err := s.db.Query(rankingQuery)
		if err == nil {
			defer rows.Close()
			
			for rows.Next() {
				var nome string
				var vendas int
				var faturamento float64
				
				if err := rows.Scan(&nome, &vendas, &faturamento); err == nil {
					topVendedores = append(topVendedores, map[string]interface{}{
						"nome":        nome,
						"vendas":      vendas,
						"faturamento": faturamento,
					})
				}
			}
		}
	}
	
	// Construir resposta
	var message string
	if totalVendas == 0 {
		message = fmt.Sprintf("Não foram encontradas vendas %s.", timeDescription)
	} else {
		message = fmt.Sprintf(
			"Foram realizadas %d vendas %s, com faturamento total de R$ %.2f e ticket médio de R$ %.2f.",
			totalVendas, timeDescription, faturamentoTotal, ticketMedio,
		)
		
		if vendedoresAtivos > 1 {
			message += fmt.Sprintf(" Total de %d vendedores ativos no período.", vendedoresAtivos)
		}
	}
	
	data := map[string]interface{}{
		"total_vendas":     totalVendas,
		"faturamento":      faturamentoTotal,
		"ticket_medio":     ticketMedio,
		"vendedores_ativos": vendedoresAtivos,
		"periodo":          timeDescription,
	}
	
	if len(topVendedores) > 0 {
		data["ranking_vendedores"] = topVendedores
		message += "\n\nRanking dos vendedores:"
		for i, v := range topVendedores {
			nome := v["nome"].(string)
			faturamento := v["faturamento"].(float64)
			message += fmt.Sprintf("\n%d. %s - R$ %.2f", i+1, nome, faturamento)
		}
	}
	
	return &models.AgentResponse{
		Success: true,
		Message: message,
		Data:    data,
	}, nil
}