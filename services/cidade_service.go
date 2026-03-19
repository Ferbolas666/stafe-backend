// services/cidade_service.go
package services

import (
	"api_backend_go/models"
	"context"
)

// Lista todos os estados
func GetEstados() ([]models.Estado, error) {
	ctx := context.Background()

	rows, err := PostgresPool.Query(ctx,
		`SELECT cod_estado, uf, nome
		 FROM estados
		 ORDER BY uf`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var estados []models.Estado
	for rows.Next() {
		var e models.Estado
		if err := rows.Scan(&e.CodEstado, &e.UF, &e.Nome); err != nil {
			return nil, err
		}
		estados = append(estados, e)
	}
	return estados, nil
}

// Lista cidades por cod_estado
func GetCidadesByEstado(codEstado int) ([]models.Cidade, error) {
	ctx := context.Background()

	rows, err := PostgresPool.Query(ctx,
		`SELECT cod_cidade, nome
		 FROM cidades
		 WHERE cod_estado = $1
		 ORDER BY nome`, codEstado)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var cidades []models.Cidade
	for rows.Next() {
		var c models.Cidade
		if err := rows.Scan(&c.CodCidade, &c.Nome); err != nil {
			return nil, err
		}
		cidades = append(cidades, c)
	}
	return cidades, nil
}
