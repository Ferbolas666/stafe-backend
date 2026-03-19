package models

type AtualizarStatusResponse struct {
	Status   string `json:"status"`
	Mensagem string `json:"mensagem"`
	Linhas   int64  `json:"linhas"`
}
