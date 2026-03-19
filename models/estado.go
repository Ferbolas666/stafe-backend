// models/estado.go
package models

type Estado struct {
	CodEstado int    `json:"cod_estado"`
	UF        string `json:"uf"`
	Nome      string `json:"nome"` // enviado, mas front só mostra UF
}
