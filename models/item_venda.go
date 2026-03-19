package models

import "time"

type ItemVenda struct {
	CodItensVenda int       `json:"cod_itens_venda"`
	CodVenda      int       `json:"cod_venda"`
	CodCliente    int       `json:"cod_cliente"` // ← novo
	CodProduto    int       `json:"cod_produto"`
	Qtde          float64   `json:"qtde"`
	ValorUnitario float64   `json:"valor_unitario"`
	ValorTotal    float64   `json:"valor_total"`
	ObsItem       string    `json:"obs_item"`
	Cancelado     string    `json:"cancelado"` // BPCHAR
	DataPedido    time.Time `json:"data_pedido"`
	Fazenda       string    `json:"fazenda"` // BPCHAR
	Local         string    `json:"local"`   // BPCHAR
	Status        int16     `json:"status"`  // INT2
}
