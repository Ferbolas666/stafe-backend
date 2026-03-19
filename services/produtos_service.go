// services/produtos_service.go
package services

import (
	"api_backend_go/models"
	"context"
	"errors"

	"github.com/jackc/pgx/v5/pgxpool"
)

type ProdutoService struct {
	DB *pgxpool.Pool
}

func NewProdutoService(db *pgxpool.Pool) *ProdutoService {
	return &ProdutoService{DB: db}
}

// Listar todos produtos (AGORA COM IMAGEM)
func (s *ProdutoService) GetAllProdutos(ctx context.Context) ([]models.Produto, error) {
    rows, err := s.DB.Query(ctx,
        // Remove imagem_thumb_bytea do SELECT da listagem
        `SELECT cod_produto, descricao, cod_grupo, cod_unidade, preco, alterado, ativo
         FROM produtos ORDER BY cod_produto`)
    if err != nil {
        return nil, err
    }
    defer rows.Close()

    var produtos []models.Produto
    for rows.Next() {
        var p models.Produto
        err := rows.Scan(&p.CodProduto, &p.Descricao, &p.CodGrupo, &p.CodUnidade,
            &p.Preco, &p.Alterado, &p.Ativo)
        if err != nil {
            return nil, err
        }
        produtos = append(produtos, p)
    }
    return produtos, nil
}

// Buscar produto por ID (AGORA COM IMAGEM)
func (s *ProdutoService) GetProdutoByID(ctx context.Context, id int) (*models.Produto, error) {
	row := s.DB.QueryRow(ctx,
		`SELECT cod_produto, descricao, cod_grupo, cod_unidade, preco, alterado, ativo, imagem_thumb_bytea 
		 FROM produtos WHERE cod_produto=$1`, id)

	var p models.Produto
	err := row.Scan(&p.CodProduto, &p.Descricao, &p.CodGrupo, &p.CodUnidade,
		&p.Preco, &p.Alterado, &p.Ativo, &p.ImagemThumbBytea)
	if err != nil {
		return nil, errors.New("produto não encontrado")
	}
	return &p, nil
}

// Criar novo produto (AGORA COM IMAGEM)
func (s *ProdutoService) CreateProduto(ctx context.Context, p *models.Produto) error {
	query := `INSERT INTO produtos 
	          (descricao, cod_grupo, cod_unidade, preco, alterado, ativo, imagem_thumb_bytea) 
	          VALUES ($1, $2, $3, $4, $5, $6, $7) 
	          RETURNING cod_produto`

	return s.DB.QueryRow(ctx, query,
		p.Descricao, p.CodGrupo, p.CodUnidade, p.Preco, p.Alterado, p.Ativo, p.ImagemThumbBytea,
	).Scan(&p.CodProduto)
}

// Atualizar produto (AGORA COM IMAGEM)
func (s *ProdutoService) UpdateProduto(ctx context.Context, p *models.Produto) error {
	query := `UPDATE produtos 
	          SET descricao=$1, cod_grupo=$2, cod_unidade=$3, preco=$4, alterado=$5, ativo=$6, imagem_thumb_bytea=$7 
	          WHERE cod_produto=$8`

	ct, err := s.DB.Exec(ctx, query,
		p.Descricao, p.CodGrupo, p.CodUnidade, p.Preco, p.Alterado, p.Ativo, p.ImagemThumbBytea, p.CodProduto)
	if err != nil {
		return err
	}
	if ct.RowsAffected() == 0 {
		return errors.New("produto não encontrado")
	}
	return nil
}

// Deletar produto (mantido igual)
func (s *ProdutoService) DeleteProduto(ctx context.Context, id int) error {
	ct, err := s.DB.Exec(ctx, "DELETE FROM produtos WHERE cod_produto=$1", id)
	if err != nil {
		return err
	}
	if ct.RowsAffected() == 0 {
		return errors.New("produto não encontrado")
	}
	return nil
}

// NOVO: Atualizar apenas a imagem do produto
func (s *ProdutoService) UpdateImagemProduto(ctx context.Context, id int, imagemBytes []byte) error {
	query := `UPDATE produtos SET imagem_thumb_bytea = $1 WHERE cod_produto = $2`

	ct, err := s.DB.Exec(ctx, query, imagemBytes, id)
	if err != nil {
		return err
	}
	if ct.RowsAffected() == 0 {
		return errors.New("produto não encontrado")
	}
	return nil
}

// 🔥 NOVO: Ativar produto (apenas muda o campo ativo para 1)
func (s *ProdutoService) AtivarProduto(ctx context.Context, id int) error {
	query := `UPDATE produtos SET ativo = 1 WHERE cod_produto = $1`
	ct, err := s.DB.Exec(ctx, query, id)
	if err != nil {
		return err
	}
	if ct.RowsAffected() == 0 {
		return errors.New("produto não encontrado")
	}
	return nil
}

// 🔥 NOVO: Desativar produto (apenas muda o campo ativo para 0)
func (s *ProdutoService) DesativarProduto(ctx context.Context, id int) error {
	query := `UPDATE produtos SET ativo = 0 WHERE cod_produto = $1`
	ct, err := s.DB.Exec(ctx, query, id)
	if err != nil {
		return err
	}
	if ct.RowsAffected() == 0 {
		return errors.New("produto não encontrado")
	}
	return nil
}

// 🔥 NOVO: Alternar status do produto (toggle)
func (s *ProdutoService) AlternarStatusProduto(ctx context.Context, id int) error {
	query := `UPDATE produtos SET ativo = CASE WHEN ativo = 1 THEN 0 ELSE 1 END WHERE cod_produto = $1`
	ct, err := s.DB.Exec(ctx, query, id)
	if err != nil {
		return err
	}
	if ct.RowsAffected() == 0 {
		return errors.New("produto não encontrado")
	}
	return nil
}
