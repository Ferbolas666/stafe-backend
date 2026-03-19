package models

type Empresa struct {
	CodEmpresa int
	CPFCNPJ    string
	Telefone   string
	Email      string
	Ativo      bool
	CEP        string
	UF         string
	CodCidade  int
	Endereco   string
	Numero     string
	Bairro     string
}
