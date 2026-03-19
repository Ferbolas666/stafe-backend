package services

import (
	"api_backend_go/models"
	"context"
	"errors"
	"strings"

	"github.com/jackc/pgx/v5/pgxpool"
)

type UnidadeService struct {
	DB *pgxpool.Pool
}

func NewUnidadeService(db *pgxpool.Pool) *UnidadeService {
	return &UnidadeService{DB: db}
}

// Listar todas unidades
func (s *UnidadeService) GetAllUnidades(ctx context.Context) ([]models.Unidade, error) {
	rows, err := s.DB.Query(ctx,
		`SELECT cod_unidade, simbolo, descricao, alterado
		 FROM unidade
		 ORDER BY descricao`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var unidades []models.Unidade

	for rows.Next() {
		var u models.Unidade
		var alterado *string

		err := rows.Scan(
			&u.CodUnidade,
			&u.Simbolo,
			&u.Descricao,
			&alterado,
		)
		if err != nil {
			return nil, err
		}

		if alterado != nil {
			val := strings.TrimSpace(*alterado)
			u.Alterado = &val
		}

		unidades = append(unidades, u)
	}

	return unidades, nil
}

// Buscar unidade por ID
func (s *UnidadeService) GetUnidadeByID(ctx context.Context, id int) (*models.Unidade, error) {
	row := s.DB.QueryRow(ctx,
		`SELECT cod_unidade, simbolo, descricao, alterado
		 FROM unidade
		 WHERE cod_unidade = $1`, id)

	var u models.Unidade
	var alterado *string

	err := row.Scan(
		&u.CodUnidade,
		&u.Simbolo,
		&u.Descricao,
		&alterado,
	)
	if err != nil {
		return nil, errors.New("unidade não encontrada")
	}

	if alterado != nil {
		val := strings.TrimSpace(*alterado)
		u.Alterado = &val
	}

	return &u, nil
}

// Criar nova unidade
func (s *UnidadeService) CreateUnidade(ctx context.Context, u *models.Unidade) error {
	query := `
		INSERT INTO unidade (simbolo, descricao, alterado)
		VALUES ($1, $2, $3)
		RETURNING cod_unidade
	`

	return s.DB.QueryRow(ctx, query,
		u.Simbolo,
		u.Descricao,
		u.Alterado,
	).Scan(&u.CodUnidade)
}

// Atualizar unidade
func (s *UnidadeService) UpdateUnidade(ctx context.Context, u *models.Unidade) error {
	query := `
		UPDATE unidade
		SET simbolo = $1,
		    descricao = $2,
		    alterado = $3
		WHERE cod_unidade = $4
	`

	ct, err := s.DB.Exec(ctx, query,
		u.Simbolo,
		u.Descricao,
		u.Alterado,
		u.CodUnidade,
	)
	if err != nil {
		return err
	}

	if ct.RowsAffected() == 0 {
		return errors.New("unidade não encontrada")
	}

	return nil
}

// Deletar unidade
func (s *UnidadeService) DeleteUnidade(ctx context.Context, id int) error {
	ct, err := s.DB.Exec(ctx,
		`DELETE FROM unidade WHERE cod_unidade = $1`, id)
	if err != nil {
		return err
	}

	if ct.RowsAffected() == 0 {
		return errors.New("unidade não encontrada")
	}

	return nil
}
