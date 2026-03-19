package models

import "time"

type Disponibilidade struct {
	ID           int       `json:"id"`
	CodGrupo     int       `json:"cod_grupo"`
	Periodo      string    `json:"periodo"`
	Ativo        bool      `json:"ativo"`
	CriadoEm     time.Time `json:"criado_em"`
	AtualizadoEm time.Time `json:"atualizado_em"`
}
