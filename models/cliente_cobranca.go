package models

type ClienteCobranca struct {
	Codigo     int    `json:"codigo"`
	CodCliente int    `json:"cod_cliente"`
	Descricao  string `json:"descricao"`
	Padrao     string `json:"padrao"` // 'S' ou 'N'
	CodCidade  int    `json:"cod_cidade"`
	Numero     string `json:"numero"`
	Bairro     string `json:"bairro"`
	Obs        string `json:"obs"`
	CEP        string `json:"cep"`
}
