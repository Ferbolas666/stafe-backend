// models/usuario.go
package models

type Usuario struct {
	CodUsuario int    `json:"cod_usuario"`
	CodCliente int    `json:"cod_cliente"`
	Nome       string `json:"nome"`
	Usuario    string `json:"usuario"`
	Senha      string `json:"senha,omitempty"`
	Ativo      string `json:"ativo"`
	VerPreco   string `json:"ver_preco"`
	Consumidor string `json:"consumidor"` // "S" ou "N"
	AcessoWeb  string `json:"acesso_web"` // "S" ou "N"
	AcessoApp  string `json:"acesso_app"` // "S" ou "N"
}

type FuncionarioLogin struct {
	CodFuncionario int    `json:"cod_funcionario"`
	Nome           string `json:"nome"`
	Login          string `json:"login"`
	Senha          string `json:"senha,omitempty"`
	Ativo          string `json:"ativo"`
}

// UsuarioClienteResponse é o DTO retornado para a área do cliente.
// Mapeia os campos da tabela usuarios para os nomes que o frontend espera,
// e nunca expõe senha.
type UsuarioClienteResponse struct {
	CodFuncionario int    `json:"cod_funcionario"` // = cod_usuario
	Nome           string `json:"nome"`
	Login          string `json:"login"`           // = usuario
	Ativo          string `json:"ativo"`
	Consumidor     string `json:"consumidor"`
	AcessoPortal   string `json:"acesso_portal"`   // = acesso_web
	AcessoApp      string `json:"acesso_app"`
}