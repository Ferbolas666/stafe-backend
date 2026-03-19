package services

import (
	"api_backend_go/models"
	"context"
	"fmt"
	"strings"
	"time"
)

// FiltrosHistorico define os filtros opcionais
type FiltrosHistorico struct {
	DataInicio *time.Time
	DataFim    *time.Time
	Status     *int
	ClienteID  int
	Sort       string // ex: "entrega_desc", "data_desc", etc.
	Limit      int    // número máximo de registros
}

// ListarHistorico retorna a lista de pedidos do histórico aplicando os filtros
func ListarHistorico(ctx context.Context, filtros FiltrosHistorico) ([]models.HistoricoPedido, error) {
	query := `
		SELECT 
			iv.cod_venda,
			iv.status,
			iv.data_pedido,
			iv.hora,
			iv.local,
			iv.imagem_cliente,
			iv.imagem_pedido,
			iv.imagem_pedido_2,
			iv.imagem_pedido_3,
			iv.hora_foto,
			iv.local_foto,
			iv.avaliacao,
			iv.avaliacao_observacao,
			v.data as data_venda,
			MIN(iv.cod_itens_venda) as cod_itens_venda,
			COUNT(iv.cod_itens_venda) as total_itens,
			SUM(iv.qtde) as total_quantidade,
			SUM(iv.valor_total) as valor_total_pedido,
			STRING_AGG(p.descricao, ', ' ORDER BY iv.cod_itens_venda) as produtos_nomes,
			c.nome as nome_cliente
		FROM itens_vendas iv
		JOIN produtos p ON iv.cod_produto = p.cod_produto
		JOIN vendas v ON iv.cod_venda = v.cod_venda
		JOIN clientes c ON v.cod_cliente = c.cod_cliente
	`

	var conditions []string
	var args []interface{}
	argCounter := 1

	if filtros.DataInicio != nil {
		conditions = append(conditions, fmt.Sprintf("iv.data_pedido >= $%d", argCounter))
		args = append(args, filtros.DataInicio)
		argCounter++
	}
	if filtros.DataFim != nil {
		conditions = append(conditions, fmt.Sprintf("iv.data_pedido <= $%d", argCounter))
		args = append(args, filtros.DataFim)
		argCounter++
	}
	if filtros.Status != nil {
		conditions = append(conditions, fmt.Sprintf("iv.status = $%d", argCounter))
		args = append(args, *filtros.Status)
		argCounter++
	}
	if filtros.ClienteID != 0 {
		conditions = append(conditions, fmt.Sprintf("v.cod_cliente = $%d", argCounter))
		args = append(args, filtros.ClienteID)
		argCounter++
	}

	if len(conditions) > 0 {
		query += " WHERE " + strings.Join(conditions, " AND ")
	}

	// GROUP BY (igual)
	query += `
		GROUP BY 
			iv.cod_venda,
			iv.status,
			iv.data_pedido,
			iv.hora,
			iv.local,
			iv.imagem_cliente,
			iv.imagem_pedido,
			iv.imagem_pedido_2,
			iv.imagem_pedido_3,
			iv.hora_foto,
			iv.local_foto,
			iv.avaliacao,
			iv.avaliacao_observacao,
			v.data,
			c.nome
	`

	// ORDER BY dinâmico baseado no parâmetro sort
	switch filtros.Sort {
	case "entrega_desc", "data_desc", "data_pedido_desc":
		query += " ORDER BY iv.data_pedido DESC, iv.cod_venda DESC"
	case "entrega_asc", "data_asc", "data_pedido_asc":
		query += " ORDER BY iv.data_pedido ASC, iv.cod_venda ASC"
	case "cliente_asc":
		query += " ORDER BY c.nome ASC, iv.data_pedido DESC"
	case "cliente_desc":
		query += " ORDER BY c.nome DESC, iv.data_pedido DESC"
	default:
		// Padrão: mais recentes primeiro
		query += " ORDER BY iv.data_pedido DESC, iv.cod_venda DESC"
	}

	// LIMIT
	if filtros.Limit > 0 {
		query += fmt.Sprintf(" LIMIT $%d", argCounter)
		args = append(args, filtros.Limit)
		argCounter++
	}

	rows, err := PostgresPool.Query(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("erro ao buscar histórico: %v", err)
	}
	defer rows.Close()

	var historico []models.HistoricoPedido
	for rows.Next() {
		var h models.HistoricoPedido
		err := rows.Scan(
			&h.CodVenda,
			&h.Status,
			&h.DataPedido,
			&h.Hora,
			&h.Local,
			&h.ImagemCliente,
			&h.ImagemPedido,
			&h.ImagemPedido2,
			&h.ImagemPedido3,
			&h.HoraFoto,
			&h.LocalFoto,
			&h.Avaliacao,
			&h.AvaliacaoObservacao,
			&h.DataVenda,
			&h.CodItensVenda,
			&h.TotalItens,
			&h.TotalQuantidade,
			&h.ValorTotalPedido,
			&h.ProdutosNomes,
			&h.NomeCliente,
		)
		if err != nil {
			return nil, fmt.Errorf("erro ao scanear histórico: %v", err)
		}
		historico = append(historico, h)
	}

	if err = rows.Err(); err != nil {
		return nil, fmt.Errorf("erro na iteração das linhas: %v", err)
	}

	return historico, nil
}
