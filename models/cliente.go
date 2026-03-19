// models/cliente.go
package models

type Cliente struct {
	CodCliente          int     `json:"cod_cliente"`
	Nome                string  `json:"nome"`
	CPF_CNPJ            string  `json:"cpf_cnpj"`
	Telefone            string  `json:"telefone"`
	Email               string  `json:"email"`
	Endereco            string  `json:"endereco"`
	Numero              string  `json:"numero"`
	Bairro              string  `json:"bairro"`
	CodCidade           int     `json:"cod_cidade"`
	Alterado            *string `json:"alterado"`
	Ativo               string  `json:"ativo"`
	Usuario             string  `json:"usuario"`
	Senha               string  `json:"senha,omitempty"`   // só usado no INSERT/UPDATE, nunca retornado
	TemSenha            bool    `json:"tem_senha"`         // true se senha cadastrada, sem expor o hash
	ParametroVerpreco   *string `json:"parametro_verpreco,omitempty"`
	CelularCliente1     *string `json:"celular_cliente_1,omitempty"`
	CelularCliente2     *string `json:"celular_cliente_2,omitempty"`
	CelularCliente3     *string `json:"celular_cliente_3,omitempty"`
	CelularCliente4     *string `json:"celular_cliente_4,omitempty"`
	CelularCliente5     *string `json:"celular_cliente_5,omitempty"`
}

type ClienteLoginRequest struct {
	Usuario string `json:"usuario" binding:"required"`
	Senha   string `json:"senha"   binding:"required"`
}