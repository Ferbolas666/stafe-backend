package services

import (
	"context"
	"log"
)

func AtualizarPedidosParaProducao() (int64, error) {
	db := PostgresPool

	query := `
		UPDATE itens_vendas
		SET status = 2
		WHERE status = 1
		  AND data_pedido = CURRENT_DATE
		  AND cancelado = 'N'
	`

	result, err := db.Exec(context.Background(), query)
	if err != nil {
		log.Printf("❌ Erro ao atualizar pedidos para produção: %v", err)
		return 0, err
	}

	linhas := result.RowsAffected()
	if linhas > 0 {
		log.Printf("✅ %d pedido(s) atualizado(s) para Em Produção", linhas)
	} else {
		log.Printf("ℹ️ Nenhum pedido para atualizar hoje")
	}

	return linhas, nil
}
