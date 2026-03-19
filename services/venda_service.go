// services/venda_service.go
package services

import (
	"api_backend_go/models"
	"context"
	"fmt"
)

func GetTodosItensVenda() ([]models.ItemVenda, error) {
	ctx := context.Background()

	rows, err := PostgresPool.Query(ctx, `
		SELECT
			iv.COD_ITENS_VENDA,
			iv.COD_VENDA,
			v.COD_CLIENTE,
			iv.COD_PRODUTO,
			iv.QTDE,
			iv.VALOR_UNITARIO,
			iv.VALOR_TOTAL,
			iv.OBS_ITEM,
			iv.CANCELADO,
			iv.DATA_PEDIDO,
			iv.FAZENDA,
			iv.LOCAL,
			iv.STATUS
		FROM ITENS_VENDAS iv
		JOIN VENDAS v ON v.COD_VENDA = iv.COD_VENDA
		ORDER BY iv.COD_ITENS_VENDA DESC
	`)
	if err != nil {
		return nil, fmt.Errorf("erro ao buscar itens_vendas: %v", err)
	}
	defer rows.Close()

	var itens []models.ItemVenda

	for rows.Next() {
		var i models.ItemVenda
		err := rows.Scan(
			&i.CodItensVenda,
			&i.CodVenda,
			&i.CodCliente,
			&i.CodProduto,
			&i.Qtde,
			&i.ValorUnitario,
			&i.ValorTotal,
			&i.ObsItem,
			&i.Cancelado,
			&i.DataPedido,
			&i.Fazenda,
			&i.Local,
			&i.Status,
		)
		if err != nil {
			return nil, err
		}
		itens = append(itens, i)
	}

	return itens, nil
}

func GetItensVendaByCliente(codCliente int) ([]models.ItemVenda, error) {
    ctx := context.Background()
    rows, err := PostgresPool.Query(ctx, `
        SELECT
            iv.COD_ITENS_VENDA,
            iv.COD_VENDA,
            v.COD_CLIENTE,
            iv.COD_PRODUTO,
            iv.QTDE,
            iv.VALOR_UNITARIO,
            iv.VALOR_TOTAL,
            iv.OBS_ITEM,
            iv.CANCELADO,
            iv.DATA_PEDIDO,
            iv.FAZENDA,
            iv.LOCAL,
            iv.STATUS
        FROM ITENS_VENDAS iv
        JOIN VENDAS v ON v.COD_VENDA = iv.COD_VENDA
        WHERE v.COD_CLIENTE = $1
        ORDER BY iv.COD_ITENS_VENDA DESC
    `, codCliente)
    if err != nil {
        return nil, fmt.Errorf("erro ao buscar itens_vendas: %v", err)
    }
    defer rows.Close()

    var itens []models.ItemVenda
    for rows.Next() {
        var i models.ItemVenda
        err := rows.Scan(
            &i.CodItensVenda, &i.CodVenda, &i.CodCliente,
            &i.CodProduto, &i.Qtde, &i.ValorUnitario, &i.ValorTotal,
            &i.ObsItem, &i.Cancelado, &i.DataPedido,
            &i.Fazenda, &i.Local, &i.Status,
        )
        if err != nil {
            return nil, err
        }
        itens = append(itens, i)
    }
    return itens, nil
}