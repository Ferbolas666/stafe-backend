package services

import (
	"api_backend_go/models"
	"context"
)

func GetCardapio() ([]models.CardapioGrupo, error) {
	db := PostgresPool

	query := `
        SELECT 
            g.cod_grupo, g.descricao,
            p.cod_produto, p.descricao, p.preco
        FROM grupos g
        LEFT JOIN produtos p ON p.cod_grupo = g.cod_grupo
        ORDER BY g.descricao, p.descricao;
    `

	rows, err := db.Query(context.Background(), query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	gruposMap := make(map[int]models.CardapioGrupo)

	for rows.Next() {
		var gID int
		var gDesc string
		var pID *int
		var pDesc *string
		var pPreco *float64

		if err := rows.Scan(&gID, &gDesc, &pID, &pDesc, &pPreco); err != nil {
			return nil, err
		}

		if _, ok := gruposMap[gID]; !ok {
			gruposMap[gID] = models.CardapioGrupo{
				CodGrupo:  gID,
				Descricao: gDesc,
				Produtos:  []models.CardapioProduto{},
			}
		}

		if pID != nil && pDesc != nil {
			grupo := gruposMap[gID]
			grupo.Produtos = append(grupo.Produtos, models.CardapioProduto{
				CodProduto: *pID,
				Descricao:  *pDesc,
				Preco:      pPreco,
			})
			gruposMap[gID] = grupo
		}
	}

	// Converter map para slice
	cardapio := []models.CardapioGrupo{}
	for _, g := range gruposMap {
		cardapio = append(cardapio, g)
	}

	return cardapio, nil
}
