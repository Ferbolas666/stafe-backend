package models

type Grupo struct {
	CodGrupo    int    `json:"cod_grupo" db:"cod_grupo"`
	Descricao   string `json:"descricao" db:"descricao"`
	ImagemBytea []byte `json:"imagem_bytea,omitempty" db:"imagem_bytea"`
}
