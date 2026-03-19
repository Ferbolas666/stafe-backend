// models/produto.go
package models

type Produto struct {
	CodProduto       int      `json:"cod_produto"`
	Descricao        string   `json:"descricao" binding:"required"`
	CodGrupo         *int     `json:"cod_grupo,omitempty"`
	CodUnidade       *int     `json:"cod_unidade,omitempty"`
	Preco            *float64 `json:"preco,omitempty"`
	Alterado         *int     `json:"alterado,omitempty"` // ✅ MUDEI: *int em vez de *string
	Ativo            int      `json:"ativo"`              // ✅ JÁ ESTÁ CERTO: int
	ImagemThumbBytea []byte   `json:"imagem_thumb_bytea,omitempty"`
}
