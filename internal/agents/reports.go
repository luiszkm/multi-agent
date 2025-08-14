package agents

import (
	"database/sql"
	"fmt"
	"time"
	"multi-agent/pkg/models"
)

type ReportsAgent struct {
	db *sql.DB
}

// NewReportsAgent cria uma nova instância do agente de relatórios
func NewReportsAgent(db *sql.DB) *ReportsAgent {
	return &ReportsAgent{
		db: db,
	}
}

// Execute executa uma geração de relatório
func (r *ReportsAgent) Execute(params map[string]string) (*models.AgentResponse, error) {
	tipo := params["tipo"]
	periodo := params["periodo"]
	formato := params["formato"]
	
	// Determinar tipo de relatório
	switch tipo {
	case "vendas", "faturamento":
		return r.generateSalesReport(periodo, formato)
	case "leads", "prospeccao":
		return r.generateLeadsReport(periodo, formato)
	case "performance", "desempenho":
		return r.generatePerformanceReport(periodo, formato)
	default:
		return r.generateDefaultReport(periodo, formato)
	}
}

// generateSalesReport gera relatório de vendas
func (r *ReportsAgent) generateSalesReport(periodo, formato string) (*models.AgentResponse, error) {
	var whereClause string
	var timeDescription string
	
	switch periodo {
	case "semana", "esta_semana":
		whereClause = "WHERE v.data >= DATE_TRUNC('week', CURRENT_DATE)"
		timeDescription = "da semana"
	case "mes", "este_mes":
		whereClause = "WHERE DATE_TRUNC('month', v.data) = DATE_TRUNC('month', CURRENT_DATE)"
		timeDescription = "do mês"
	case "trimestre":
		whereClause = "WHERE DATE_TRUNC('quarter', v.data) = DATE_TRUNC('quarter', CURRENT_DATE)"
		timeDescription = "do trimestre"
	case "ano":
		whereClause = "WHERE DATE_TRUNC('year', v.data) = DATE_TRUNC('year', CURRENT_DATE)"
		timeDescription = "do ano"
	default:
		whereClause = "WHERE DATE_TRUNC('month', v.data) = DATE_TRUNC('month', CURRENT_DATE)"
		timeDescription = "do mês"
	}
	
	// Query para dados detalhados do relatório
	query := fmt.Sprintf(`
		SELECT 
			f.nome as vendedor,
			f.departamento,
			COUNT(v.id) as total_vendas,
			SUM(v.valor) as faturamento,
			AVG(v.valor) as ticket_medio,
			MIN(v.data) as primeira_venda,
			MAX(v.data) as ultima_venda,
			STRING_AGG(DISTINCT v.produto, ', ' ORDER BY v.produto) as produtos_vendidos
		FROM vendas v
		JOIN funcionarios f ON v.funcionario_id = f.id
		%s
		GROUP BY f.id, f.nome, f.departamento
		ORDER BY faturamento DESC
	`, whereClause)
	
	rows, err := r.db.Query(query)
	if err != nil {
		return nil, fmt.Errorf("failed to query sales report: %w", err)
	}
	defer rows.Close()
	
	var reportData []map[string]interface{}
	var totalFaturamento float64
	var totalVendas int
	
	for rows.Next() {
		var vendedor, departamento, produtosVendidos string
		var totalVendasVendedor int
		var faturamento, ticketMedio float64
		var primeiraVenda, ultimaVenda time.Time
		
		err := rows.Scan(
			&vendedor, &departamento, &totalVendasVendedor, 
			&faturamento, &ticketMedio, &primeiraVenda, 
			&ultimaVenda, &produtosVendidos,
		)
		if err != nil {
			continue
		}
		
		reportData = append(reportData, map[string]interface{}{
			"vendedor":         vendedor,
			"departamento":     departamento,
			"total_vendas":     totalVendasVendedor,
			"faturamento":      faturamento,
			"ticket_medio":     ticketMedio,
			"primeira_venda":   primeiraVenda.Format("02/01/2006"),
			"ultima_venda":     ultimaVenda.Format("02/01/2006"),
			"produtos":         produtosVendidos,
		})
		
		totalFaturamento += faturamento
		totalVendas += totalVendasVendedor
	}
	
	message := fmt.Sprintf(
		"Relatório de vendas %s gerado com sucesso!\n\nResumo executivo:\n• Total de vendas: %d\n• Faturamento total: R$ %.2f\n• Ticket médio geral: R$ %.2f\n• Vendedores ativos: %d",
		timeDescription, totalVendas, totalFaturamento, 
		totalFaturamento/float64(max(totalVendas, 1)), len(reportData),
	)
	
	if len(reportData) > 0 {
		message += "\n\nDetalhes por vendedor:"
		for i, data := range reportData {
			if i < 5 { // Mostrar apenas top 5 na mensagem
				message += fmt.Sprintf(
					"\n%d. %s - %d vendas (R$ %.2f)",
					i+1, data["vendedor"], data["total_vendas"], data["faturamento"],
				)
			}
		}
		if len(reportData) > 5 {
			message += fmt.Sprintf("\n... e mais %d vendedores", len(reportData)-5)
		}
	}
	
	result := map[string]interface{}{
		"tipo":              "vendas",
		"periodo":           timeDescription,
		"formato":           formato,
		"total_vendas":      totalVendas,
		"faturamento_total": totalFaturamento,
		"vendedores_count":  len(reportData),
		"dados":             reportData,
		"gerado_em":         time.Now().Format("02/01/2006 15:04:05"),
	}
	
	return &models.AgentResponse{
		Success: true,
		Message: message,
		Data:    result,
	}, nil
}

// generateLeadsReport gera relatório de leads
func (r *ReportsAgent) generateLeadsReport(periodo, formato string) (*models.AgentResponse, error) {
	var whereClause string
	var timeDescription string
	
	switch periodo {
	case "semana", "esta_semana":
		whereClause = "WHERE l.data_contato >= DATE_TRUNC('week', CURRENT_DATE)"
		timeDescription = "da semana"
	case "mes", "este_mes":
		whereClause = "WHERE DATE_TRUNC('month', l.data_contato) = DATE_TRUNC('month', CURRENT_DATE)"
		timeDescription = "do mês"
	default:
		whereClause = "WHERE DATE_TRUNC('month', l.data_contato) = DATE_TRUNC('month', CURRENT_DATE)"
		timeDescription = "do mês"
	}
	
	query := fmt.Sprintf(`
		SELECT 
			l.nome,
			l.email,
			l.telefone,
			l.empresa,
			l.fonte,
			l.status,
			COALESCE(f.nome, 'Não atribuído') as responsavel,
			COALESCE(l.valor_estimado, 0) as valor_estimado,
			l.data_contato,
			l.observacoes
		FROM leads l
		LEFT JOIN funcionarios f ON l.responsavel_id = f.id
		%s
		ORDER BY l.data_contato DESC
	`, whereClause)
	
	rows, err := r.db.Query(query)
	if err != nil {
		return nil, fmt.Errorf("failed to query leads report: %w", err)
	}
	defer rows.Close()
	
	var reportData []map[string]interface{}
	statusCount := make(map[string]int)
	fonteCount := make(map[string]int)
	var valorTotalEstimado float64
	
	for rows.Next() {
		var nome, email, telefone, empresa, fonte, status, responsavel, observacoes string
		var valorEstimado float64
		var dataContato time.Time
		
		err := rows.Scan(
			&nome, &email, &telefone, &empresa, &fonte, 
			&status, &responsavel, &valorEstimado, 
			&dataContato, &observacoes,
		)
		if err != nil {
			continue
		}
		
		reportData = append(reportData, map[string]interface{}{
			"nome":           nome,
			"email":          email,
			"telefone":       telefone,
			"empresa":        empresa,
			"fonte":          fonte,
			"status":         status,
			"responsavel":    responsavel,
			"valor_estimado": valorEstimado,
			"data_contato":   dataContato.Format("02/01/2006"),
			"observacoes":    observacoes,
		})
		
		statusCount[status]++
		fonteCount[fonte]++
		valorTotalEstimado += valorEstimado
	}
	
	message := fmt.Sprintf(
		"Relatório de leads %s gerado com sucesso!\n\nResumo executivo:\n• Total de leads: %d\n• Valor total estimado: R$ %.2f",
		timeDescription, len(reportData), valorTotalEstimado,
	)
	
	if len(statusCount) > 0 {
		message += "\n• Status dos leads:"
		for status, count := range statusCount {
			message += fmt.Sprintf("\n  - %s: %d", status, count)
		}
	}
	
	if len(fonteCount) > 0 {
		message += "\n• Leads por fonte:"
		for fonte, count := range fonteCount {
			message += fmt.Sprintf("\n  - %s: %d", fonte, count)
		}
	}
	
	result := map[string]interface{}{
		"tipo":                "leads",
		"periodo":             timeDescription,
		"formato":             formato,
		"total_leads":         len(reportData),
		"valor_total_estimado": valorTotalEstimado,
		"distribuicao_status": statusCount,
		"distribuicao_fonte":  fonteCount,
		"dados":               reportData,
		"gerado_em":           time.Now().Format("02/01/2006 15:04:05"),
	}
	
	return &models.AgentResponse{
		Success: true,
		Message: message,
		Data:    result,
	}, nil
}

// generatePerformanceReport gera relatório de performance
func (r *ReportsAgent) generatePerformanceReport(periodo, formato string) (*models.AgentResponse, error) {
	// Combinar dados de vendas e leads para performance
	message := "Relatório de performance combinando dados de vendas e leads ainda não implementado completamente. Use relatórios específicos de vendas ou leads."
	
	return &models.AgentResponse{
		Success: true,
		Message: message,
		Data: map[string]interface{}{
			"tipo":      "performance",
			"status":    "em_desenvolvimento",
			"gerado_em": time.Now().Format("02/01/2006 15:04:05"),
		},
	}, nil
}

// generateDefaultReport gera relatório padrão
func (r *ReportsAgent) generateDefaultReport(periodo, formato string) (*models.AgentResponse, error) {
	message := "Posso gerar relatórios de:\n• Vendas (vendas/faturamento)\n• Leads (leads/prospecção)\n• Performance (desempenho)\n\nEspecifique o tipo de relatório desejado."
	
	return &models.AgentResponse{
		Success: true,
		Message: message,
		Data: map[string]interface{}{
			"tipos_disponiveis": []string{"vendas", "leads", "performance"},
			"formatos_suportados": []string{"json", "csv", "pdf"},
		},
	}, nil
}

// max helper function
func max(a, b int) int {
	if a > b {
		return a
	}
	return b
}