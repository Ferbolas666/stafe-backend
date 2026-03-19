package models

// NO MODEL, FAZ ASSIM:
type Funcionario struct {
	CodFuncionario int     `json:"cod_funcionario"`
	Nome           string  `json:"nome"`
	Login          string  `json:"login"`
	Senha          string  `json:"senha,omitempty"`
	Ativo          string  `json:"ativo"`
	Foto           *string `json:"foto,omitempty"` // ✅ PONTEIRO!
}
