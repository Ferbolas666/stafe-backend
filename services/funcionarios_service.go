package services

import (
	"api_backend_go/models"
	"context"
	"errors"

	"golang.org/x/crypto/bcrypt"
)

// ✅ FUNÇÃO SIMPLIFICADA - SÓ CRIA FUNCIONÁRIO SEM PERMISSÕES (AGORA COM HASH)
func CriarFuncionario(f models.Funcionario) error {
	db := PostgresPool

	// 1️⃣ Gerar hash da senha (custo padrão = 10)
	hash, err := bcrypt.GenerateFromPassword([]byte(f.Senha), bcrypt.DefaultCost)
	if err != nil {
		return err
	}
	f.Senha = string(hash) // substitui pelo hash

	queryFunc := `
		INSERT INTO funcionarios (nome, login, senha, ativo, foto)
		VALUES ($1, $2, $3, $4, $5)
		RETURNING cod_funcionario;
	`

	var codFuncionario int
	err = db.QueryRow(context.Background(), queryFunc,
		f.Nome, f.Login, f.Senha, f.Ativo, f.Foto,
	).Scan(&codFuncionario)

	return err
}

// ✅ FUNÇÃO SIMPLIFICADA - SÓ ATUALIZA FUNCIONÁRIO (AGORA COM HASH CONDICIONAL)
func AtualizarFuncionario(id int, f models.Funcionario) error {
	db := PostgresPool

	// 2️⃣ Se a senha foi enviada (não vazia), faz o hash
	if f.Senha != "" {
		hash, err := bcrypt.GenerateFromPassword([]byte(f.Senha), bcrypt.DefaultCost)
		if err != nil {
			return err
		}
		f.Senha = string(hash)
	} else {
		// Se a senha veio vazia, buscamos a senha atual do banco para não alterá-la
		existente, err := BuscarFuncionario(id)
		if err != nil {
			return err
		}
		f.Senha = existente.Senha // mantém a senha antiga
	}

	queryFunc := `
		UPDATE funcionarios
		SET nome = $1,
		    login = $2,
		    senha = $3,
		    ativo = $4,
		    foto = $5
		WHERE cod_funcionario = $6;
	`

	result, err := db.Exec(context.Background(), queryFunc,
		f.Nome, f.Login, f.Senha, f.Ativo, f.Foto, id,
	)
	if err != nil {
		return err
	}

	if result.RowsAffected() == 0 {
		return errors.New("funcionario não encontrado")
	}

	return nil
}

// ✅ FUNÇÃO SIMPLIFICADA - SÓ LISTA FUNCIONÁRIOS
func ListarFuncionarios() ([]models.Funcionario, error) {
	db := PostgresPool

	query := `
		SELECT cod_funcionario, nome, login, senha, ativo, foto
		FROM funcionarios
		ORDER BY cod_funcionario ASC;
	`

	rows, err := db.Query(context.Background(), query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	funcionarios := []models.Funcionario{}

	for rows.Next() {
		var f models.Funcionario

		err := rows.Scan(
			&f.CodFuncionario,
			&f.Nome,
			&f.Login,
			&f.Senha,
			&f.Ativo,
			&f.Foto,
		)
		if err != nil {
			return nil, err
		}

		funcionarios = append(funcionarios, f)
	}

	return funcionarios, nil
}

// ✅ FUNÇÃO SIMPLIFICADA - SÓ BUSCA FUNCIONÁRIO
func BuscarFuncionario(id int) (models.Funcionario, error) {
	db := PostgresPool

	query := `
		SELECT cod_funcionario, nome, login, senha, ativo, foto
		FROM funcionarios
		WHERE cod_funcionario = $1;
	`

	var f models.Funcionario

	err := db.QueryRow(context.Background(), query, id).Scan(
		&f.CodFuncionario,
		&f.Nome,
		&f.Login,
		&f.Senha,
		&f.Ativo,
		&f.Foto,
	)
	if err != nil {
		return f, err
	}

	return f, nil
}

// ✅ FUNÇÃO SIMPLIFICADA - SÓ DELETA FUNCIONÁRIO
func DeletarFuncionario(id int) error {
	db := PostgresPool

	query := `
		DELETE FROM funcionarios
		WHERE cod_funcionario = $1;
	`

	result, err := db.Exec(context.Background(), query, id)
	if err != nil {
		return err
	}

	if result.RowsAffected() == 0 {
		return errors.New("funcionario não encontrado")
	}

	return nil
}
