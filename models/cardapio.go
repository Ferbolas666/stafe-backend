package models

type CardapioProduto struct {
	CodProduto int      `json:"cod_produto"`
	Descricao  string   `json:"descricao"`
	Preco      *float64 `json:"preco,omitempty"`
}

type CardapioGrupo struct {
	CodGrupo  int               `json:"cod_grupo"`
	Descricao string            `json:"descricao"`
	Produtos  []CardapioProduto `json:"produtos"`
}
