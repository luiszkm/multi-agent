package agents

import (
	"database/sql"
	"fmt"
	"multi-agent/pkg/models"
)

type LeadsAgent struct {
	db *sql.DB
}

// NewLeadsAgent cria uma nova instância do agente de leads
func NewLeadsAgent(db *sql.DB) *LeadsAgent {
	return &LeadsAgent{
		db: db,
	}
}

// Execute executa uma consulta de leads
func (s *LeadsAgent) Execute(params map[string]string) (*models.AgentResponse, error) {
	periodo := params["periodo"]
	status := params["status"]
	fonte := params["fonte"]
	
	// Determinar período baseado no parâmetro
	var whereClause string
	var args []interface{}
	var argIndex int
	var timeDescription string
	
	switch periodo {
	case "semana", "esta_semana", "semana_atual":
		whereClause = "WHERE l.data_contato >= DATE_TRUNC('week', CURRENT_DATE)"
		timeDescription = "nesta semana"
	case "mes_atual", "este_mes", "mês", "mes":
		whereClause = "WHERE DATE_TRUNC('month', l.data_contato) = DATE_TRUNC('month', CURRENT_DATE)"
		timeDescription = "neste mês"
	case "mes_passado", "mês_passado", "ultimo_mes":
		whereClause = "WHERE DATE_TRUNC('month', l.data_contato) = DATE_TRUNC('month', CURRENT_DATE - INTERVAL '1 month')"
		timeDescription = "no mês passado"
	case "trimestre", "trimestre_atual":
		whereClause = "WHERE DATE_TRUNC('quarter', l.data_contato) = DATE_TRUNC('quarter', CURRENT_DATE)"
		timeDescription = "neste trimestre"
	default:
		// Período padrão: mês atual
		whereClause = "WHERE DATE_TRUNC('month', l.data_contato) = DATE_TRUNC('month', CURRENT_DATE)"
		timeDescription = "neste mês"
	}
	
	// Adicionar filtro por status se especificado
	if status != "" {
		argIndex++
		whereClause += fmt.Sprintf(" AND l.status = $%d", argIndex)
		args = append(args, status)
		timeDescription += fmt.Sprintf(" com status '%s'", status)
	}
	
	// Adicionar filtro por fonte se especificado
	if fonte != "" {
		argIndex++
		whereClause += fmt.Sprintf(" AND l.fonte ILIKE $%d", argIndex)
		args = append(args, "%"+fonte+"%")
		timeDescription += fmt.Sprintf(" da fonte '%s'", fonte)
	}
	
	// Query para estatísticas gerais de leads
	statsQuery := fmt.Sprintf(`
		SELECT 
			COUNT(*) as total_leads,
			COUNT(CASE WHEN l.status = 'novo' THEN 1 END) as novos,
			COUNT(CASE WHEN l.status = 'contato' THEN 1 END) as em_contato,
			COUNT(CASE WHEN l.status = 'qualificado' THEN 1 END) as qualificados,
			COUNT(CASE WHEN l.status = 'proposta' THEN 1 END) as com_proposta,
			COUNT(CASE WHEN l.status = 'fechado' THEN 1 END) as fechados,
			COUNT(CASE WHEN l.status = 'perdido' THEN 1 END) as perdidos,
			COALESCE(SUM(l.valor_estimado), 0) as valor_total_estimado,
			COALESCE(AVG(l.valor_estimado), 0) as valor_medio_estimado
		FROM leads l
		LEFT JOIN funcionarios f ON l.responsavel_id = f.id
		%s
	`, whereClause)
	
	var stats struct {
		TotalLeads           int
		Novos               int
		EmContato           int
		Qualificados        int
		ComProposta         int
		Fechados            int
		Perdidos            int
		ValorTotalEstimado  float64
		ValorMedioEstimado  float64
	}
	
	err := s.db.QueryRow(statsQuery, args...).Scan(
		&stats.TotalLeads,
		&stats.Novos,
		&stats.EmContato,
		&stats.Qualificados,
		&stats.ComProposta,
		&stats.Fechados,
		&stats.Perdidos,
		&stats.ValorTotalEstimado,
		&stats.ValorMedioEstimado,
	)
	if err != nil {
		return nil, fmt.Errorf("failed to query leads stats: %w", err)
	}
	
	// Query para leads por fonte
	fonteQuery := fmt.Sprintf(`
		SELECT 
			l.fonte,
			COUNT(*) as quantidade,
			COALESCE(SUM(l.valor_estimado), 0) as valor_total
		FROM leads l
		%s
		GROUP BY l.fonte
		ORDER BY quantidade DESC
		LIMIT 5
	`, whereClause)
	
	var leadsPorFonte []map[string]interface{}
	rows, err := s.db.Query(fonteQuery, args...)
	if err == nil {
		defer rows.Close()
		
		for rows.Next() {
			var fonte string
			var quantidade int
			var valorTotal float64
			
			if err := rows.Scan(&fonte, &quantidade, &valorTotal); err == nil {
				leadsPorFonte = append(leadsPorFonte, map[string]interface{}{
					"fonte":       fonte,
					"quantidade":  quantidade,
					"valor_total": valorTotal,
				})
			}
		}
	}
	
	// Query para responsáveis mais ativos
	responsaveisQuery := fmt.Sprintf(`
		SELECT 
			f.nome,
			COUNT(*) as leads_gerenciados,
			COUNT(CASE WHEN l.status = 'fechado' THEN 1 END) as fechados
		FROM leads l
		JOIN funcionarios f ON l.responsavel_id = f.id
		%s
		GROUP BY f.id, f.nome
		ORDER BY leads_gerenciados DESC
		LIMIT 5
	`, whereClause)
	
	var responsaveis []map[string]interface{}
	rows2, err := s.db.Query(responsaveisQuery, args...)
	if err == nil {
		defer rows2.Close()
		
		for rows2.Next() {
			var nome string
			var leadsGerenciados int
			var fechados int
			
			if err := rows2.Scan(&nome, &leadsGerenciados, &fechados); err == nil {
				responsaveis = append(responsaveis, map[string]interface{}{
					"nome":             nome,
					"leads_gerenciados": leadsGerenciados,
					"fechados":         fechados,
				})
			}
		}
	}
	
	// Construir resposta
	var message string
	if stats.TotalLeads == 0 {
		message = fmt.Sprintf("Não foram encontrados leads %s.", timeDescription)
	} else {
		message = fmt.Sprintf(
			"Total de %d leads %s. Distribuição: %d novos, %d em contato, %d qualificados, %d com proposta, %d fechados, %d perdidos.",
			stats.TotalLeads, timeDescription, stats.Novos, stats.EmContato, stats.Qualificados, 
			stats.ComProposta, stats.Fechados, stats.Perdidos,
		)
		
		if stats.ValorTotalEstimado > 0 {
			message += fmt.Sprintf("\nValor total estimado: R$ %.2f (média: R$ %.2f por lead).", 
				stats.ValorTotalEstimado, stats.ValorMedioEstimado)
		}
		
		// Taxa de conversão
		if stats.TotalLeads > 0 {
			taxaConversao := (float64(stats.Fechados) / float64(stats.TotalLeads)) * 100
			message += fmt.Sprintf("\nTaxa de conversão: %.1f%%", taxaConversao)
		}
	}
	
	data := map[string]interface{}{
		"total_leads":         stats.TotalLeads,
		"novos":              stats.Novos,
		"em_contato":         stats.EmContato,
		"qualificados":       stats.Qualificados,
		"com_proposta":       stats.ComProposta,
		"fechados":           stats.Fechados,
		"perdidos":           stats.Perdidos,
		"valor_total_estimado": stats.ValorTotalEstimado,
		"valor_medio_estimado": stats.ValorMedioEstimado,
		"periodo":            timeDescription,
	}
	
	if len(leadsPorFonte) > 0 {
		data["leads_por_fonte"] = leadsPorFonte
		message += "\n\nLeads por fonte:"
		for _, fonte := range leadsPorFonte {
			message += fmt.Sprintf("\n• %s: %d leads", 
				fonte["fonte"], fonte["quantidade"])
		}
	}
	
	if len(responsaveis) > 0 {
		data["responsaveis"] = responsaveis
	}
	
	return &models.AgentResponse{
		Success: true,
		Message: message,
		Data:    data,
	}, nil
}