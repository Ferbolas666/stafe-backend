package models

type Unidade struct {
	CodUnidade int     `json:"cod_unidade"`
	Simbolo    string  `json:"simbolo"`
	Descricao  string  `json:"descricao"`
	Alterado   *string `json:"alterado"` // bpchar pd ser nulo filho
}
