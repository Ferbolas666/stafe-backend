// models/local_entrega.go
package models

type LocalEntrega struct {
	Codigo     int     `db:"codigo"      json:"codigo"`
	CodCliente int     `db:"cod_cliente" json:"cod_cliente"`
	Descricao  string  `db:"descricao"   json:"descricao"`
	Padrao     string  `db:"padrao"      json:"padrao"`
	CodCidade  *int    `db:"cod_cidade"  json:"cod_cidade"`
	Numero     string  `db:"numero"      json:"numero"`
	Bairro     string  `db:"bairro"      json:"bairro"`
	Obs        string  `db:"obs"         json:"obs"`
	Cep        string  `db:"cep"         json:"cep"`
	Endereco   string  `db:"endereco"    json:"endereco"`
	Uf         string  `db:"uf"          json:"uf"`
	Ativo      string  `db:"ativo"       json:"ativo"`
	Origem     string  `db:"origem"      json:"origem"`
}

// DTO retornado para o portal do cliente
type LocalEntregaClienteResponse struct {
	CodLocalEntrega int    `json:"cod_local_entrega"`
	Nome            string `json:"nome"`
	Padrao          string `json:"padrao"`
	CodCidade       *int   `json:"cod_cidade"`
	CidadeNome      string `json:"cidade_nome"`
	Numero          string `json:"numero"`
	Bairro          string `json:"bairro"`
	Referencia      string `json:"referencia"`
	Cep             string `json:"cep"`
	Endereco        string `json:"endereco"`
	Uf              string `json:"uf"`
	Ativo           string `json:"ativo"`
	Origem          string `json:"origem"`
}