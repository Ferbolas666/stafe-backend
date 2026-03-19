package services

import (
	"api_backend_go/models"
	"context"
	"fmt"
	"log"
)

func CreateEmpresa(e models.Empresa) error {
	ctx := context.Background()
	_, err := PostgresPool.Exec(ctx,
		`INSERT INTO empresa
		(cpf_cnpj, telefone, email, ativo, cep, uf, cod_cidade, endereco, numero, bairro)
		VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10)`,
		e.CPFCNPJ,
		e.Telefone,
		e.Email,
		e.Ativo,
		e.CEP,
		e.UF,
		e.CodCidade,
		e.Endereco,
		e.Numero,
		e.Bairro,
	)
	if err != nil {
		log.Println("Erro ao criar empresa:", err)
	}
	return err
}

// GET todas as empresas
func GetEmpresas() ([]models.Empresa, error) {
	ctx := context.Background()
	rows, err := PostgresPool.Query(ctx,
		`SELECT cod_empresa, cpf_cnpj, telefone, email, ativo, cep, uf, cod_cidade, endereco, numero, bairro
		 FROM empresa`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	empresas := []models.Empresa{}
	for rows.Next() {
		var e models.Empresa
		if err := rows.Scan(
			&e.CodEmpresa,
			&e.CPFCNPJ,
			&e.Telefone,
			&e.Email,
			&e.Ativo,
			&e.CEP,
			&e.UF,
			&e.CodCidade,
			&e.Endereco,
			&e.Numero,
			&e.Bairro,
		); err != nil {
			return nil, err
		}
		empresas = append(empresas, e)
	}
	return empresas, nil
}

func UpdateEmpresa(e models.Empresa) error {
	ctx := context.Background()
	query := `
		UPDATE empresa
		SET cpf_cnpj=$1, telefone=$2, email=$3, ativo=$4, cep=$5,
		    uf=$6, cod_cidade=$7, endereco=$8, numero=$9, bairro=$10
		WHERE cod_empresa=$11
	`
	_, err := PostgresPool.Exec(ctx, query,
		e.CPFCNPJ,
		e.Telefone,
		e.Email,
		e.Ativo,
		e.CEP,
		e.UF,
		e.CodCidade,
		e.Endereco,
		e.Numero,
		e.Bairro,
		e.CodEmpresa,
	)
	if err != nil {
		return fmt.Errorf("erro ao atualizar empresa: %v", err)
	}
	return nil
}

func DeleteEmpresa(codEmpresa int) error {
	ctx := context.Background()
	query := `DELETE FROM empresa WHERE cod_empresa=$1`
	_, err := PostgresPool.Exec(ctx, query, codEmpresa)
	if err != nil {
		return fmt.Errorf("erro ao deletar empresa: %v", err)
	}
	return nil
}
