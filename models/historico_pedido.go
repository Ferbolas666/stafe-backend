package models

import (
	"time"
)

// HistoricoPedido representa um pedido no histórico com dados agregados
type HistoricoPedido struct {
	CodVenda            int        `json:"cod_venda"`
	Status              int        `json:"status"` // smallint → int
	DataPedido          *time.Time `json:"data_pedido"`
	Hora                *string    `json:"hora"` // time without time zone
	Local               *string    `json:"local"`
	ImagemCliente       []byte     `json:"imagem_cliente"` // bytea
	ImagemPedido        []byte     `json:"imagem_pedido"`
	ImagemPedido2       []byte     `json:"imagem_pedido_2"`
	ImagemPedido3       []byte     `json:"imagem_pedido_3"`
	HoraFoto            *string    `json:"hora_foto"`
	LocalFoto           *string    `json:"local_foto"`
	Avaliacao           *string    `json:"avaliacao"` // era *int, agora *string
	AvaliacaoObservacao *string    `json:"avaliacao_observacao"`
	DataVenda           *time.Time `json:"data_venda"`
	CodItensVenda       int        `json:"cod_itens_venda"`
	TotalItens          int        `json:"total_itens"`
	TotalQuantidade     float64    `json:"total_quantidade"` // numeric → float64
	ValorTotalPedido    float64    `json:"valor_total_pedido"`
	ProdutosNomes       string     `json:"produtos_nomes"`
	NomeCliente         string     `json:"nome_cliente"`
}
