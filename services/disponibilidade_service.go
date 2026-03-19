package services

import (
	"api_backend_go/models"
	"context"
	"errors"

	"github.com/jackc/pgx/v5/pgxpool"
)

type DisponibilidadeService struct {
	DB *pgxpool.Pool
}

func NewDisponibilidadeService(db *pgxpool.Pool) *DisponibilidadeService {
	return &DisponibilidadeService{DB: db}
}

func (s *DisponibilidadeService) Create(ctx context.Context, d *models.Disponibilidade) error {
	query := `
		INSERT INTO disponibilidades
			(cod_grupo, periodo, ativo, criado_em, atualizado_em)
		VALUES
			($1, $2, $3, NOW(), NOW())
		RETURNING id, criado_em, atualizado_em
	`
	return s.DB.QueryRow(
		ctx,
		query,
		d.CodGrupo,
		d.Periodo,
		d.Ativo,
	).Scan(&d.ID, &d.CriadoEm, &d.AtualizadoEm)
}

func (s *DisponibilidadeService) GetAll(ctx context.Context) ([]models.Disponibilidade, error) {
	rows, err := s.DB.Query(ctx, `
		SELECT id, cod_grupo, periodo, ativo, criado_em, atualizado_em
		FROM disponibilidades
		ORDER BY id
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var list []models.Disponibilidade
	for rows.Next() {
		var d models.Disponibilidade
		if err := rows.Scan(
			&d.ID,
			&d.CodGrupo,
			&d.Periodo,
			&d.Ativo,
			&d.CriadoEm,
			&d.AtualizadoEm,
		); err != nil {
			return nil, err
		}
		list = append(list, d)
	}
	return list, nil
}

func (s *DisponibilidadeService) Delete(ctx context.Context, id int) error {
	ct, err := s.DB.Exec(ctx, `DELETE FROM disponibilidades WHERE id=$1`, id)
	if err != nil {
		return err
	}
	if ct.RowsAffected() == 0 {
		return errors.New("registro não encontrado")
	}
	return nil
}
