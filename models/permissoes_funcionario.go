package models

import "time"

type PermissoesFuncionario struct {
	ID                     int       `json:"id"`
	CodFuncionario         int       `json:"cod_funcionario"`
	ClientesVer            string    `json:"clientes_ver"`
	ClientesEditar         string    `json:"clientes_editar"`
	FuncionariosVer        string    `json:"funcionarios_ver"`
	FuncionariosEditar     string    `json:"funcionarios_editar"`
	GruposVer              string    `json:"grupos_ver"`
	GruposEditar           string    `json:"grupos_editar"`
	ProdutosVer            string    `json:"produtos_ver"`
	ProdutosEditar         string    `json:"produtos_editar"`
	ProdutosGruposVer      string    `json:"produtos_grupos_ver"`
	ProdutosGruposEditar   string    `json:"produtos_grupos_editar"`
	ProdutosCozinhasVer    string    `json:"produtos_cozinhas_ver"`
	ProdutosCozinhasEditar string    `json:"produtos_cozinhas_editar"`
	CardapioAlmocoVer      string    `json:"cardapio_almoco_ver"`
	CardapioAlmocoEditar   string    `json:"cardapio_almoco_editar"`
	CardapioJantarVer      string    `json:"cardapio_jantar_ver"`
	CardapioJantarEditar   string    `json:"cardapio_jantar_editar"`
	CardapioCafeVer        string    `json:"cardapio_cafe_ver"`
	CardapioCafeEditar     string    `json:"cardapio_cafe_editar"`
	LimitesVer             string    `json:"limites_ver"`
	LimitesEditar          string    `json:"limites_editar"`
	CriadoEm               time.Time `json:"criado_em"`
	AtualizadoEm           time.Time `json:"atualizado_em"`
}
