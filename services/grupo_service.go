package services

import (
	"api_backend_go/models"
	"context"
	"errors"
)

func ListarGrupos() ([]models.Grupo, error) {
	db := PostgresPool

	query := `SELECT cod_grupo, descricao, imagem_bytea FROM grupos ORDER BY cod_grupo ASC;`
	rows, err := db.Query(context.Background(), query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	grupos := []models.Grupo{}
	for rows.Next() {
		var g models.Grupo
		if err := rows.Scan(&g.CodGrupo, &g.Descricao, &g.ImagemBytea); err != nil {
			return nil, err
		}
		grupos = append(grupos, g)
	}

	return grupos, nil
}

func BuscarGrupo(id int) (models.Grupo, error) {
	db := PostgresPool

	query := `SELECT cod_grupo, descricao, imagem_bytea FROM grupos WHERE cod_grupo=$1;`
	var g models.Grupo
	err := db.QueryRow(context.Background(), query, id).Scan(&g.CodGrupo, &g.Descricao, &g.ImagemBytea)
	if err != nil {
		return g, err
	}
	return g, nil
}

func CriarGrupo(g models.Grupo) error {
	db := PostgresPool

	query := `INSERT INTO grupos (descricao, imagem_bytea) VALUES ($1, $2);`
	_, err := db.Exec(context.Background(), query, g.Descricao, g.ImagemBytea)
	return err
}

func AtualizarGrupo(g models.Grupo) error {
	db := PostgresPool

	query := `UPDATE grupos SET descricao=$1, imagem_bytea=$2 WHERE cod_grupo=$3;`
	result, err := db.Exec(context.Background(), query, g.Descricao, g.ImagemBytea, g.CodGrupo)
	if err != nil {
		return err
	}

	if result.RowsAffected() == 0 {
		return errors.New("grupo não encontrado")
	}
	return nil
}

func DeletarGrupo(id int) error {
	db := PostgresPool

	query := `DELETE FROM grupos WHERE cod_grupo=$1;`
	result, err := db.Exec(context.Background(), query, id)
	if err != nil {
		return err
	}

	if result.RowsAffected() == 0 {
		return errors.New("grupo não encontrado")
	}
	return nil
}

// Atualizar apenas a imagem do grupo
func AtualizarImagemGrupo(id int, imagemBytes []byte) error {
	db := PostgresPool

	query := `UPDATE grupos SET imagem_bytea=$1 WHERE cod_grupo=$2;`
	result, err := db.Exec(context.Background(), query, imagemBytes, id)
	if err != nil {
		return err
	}

	if result.RowsAffected() == 0 {
		return errors.New("grupo não encontrado")
	}
	return nil
}
