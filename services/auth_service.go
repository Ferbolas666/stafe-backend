// services/auth_service.go
package services

import (
	"api_backend_go/models"
	"context"
	"errors"
)

func LoginSistema(ctx context.Context, usuario, senha string) (*models.Usuario, error) {
	// 1º TENTA NO CLIENTE (MASTER/DONO)
	row := PostgresPool.QueryRow(ctx, `
		SELECT 
			cod_cliente as cod_usuario,
			cod_cliente,
			usuario,
			'1' as ativo
		FROM clientes
		WHERE usuario = $1
		  AND senha = $2
	`, usuario, senha)

	var u models.Usuario
	err := row.Scan(
		&u.CodUsuario,
		&u.CodCliente,
		&u.Usuario,
		&u.Ativo,
	)

	// Se achou no cliente, retorna
	if err == nil {
		return &u, nil
	}

	// 2º SE NÃO ACHOU, TENTA NO USUARIO (FUNCIONÁRIO)
	row = PostgresPool.QueryRow(ctx, `
		SELECT 
			cod_usuario,
			cod_cliente,
			usuario,
			ativo
		FROM usuarios
		WHERE usuario = $1
		  AND senha = $2
		  AND ativo = 'S'
	`, usuario, senha)

	err = row.Scan(
		&u.CodUsuario,
		&u.CodCliente,
		&u.Usuario,
		&u.Ativo,
	)

	if err != nil {
		return nil, errors.New("usuário ou senha inválidos")
	}

	return &u, nil
}

func LoginCozinha(ctx context.Context, login, senha string) (*models.FuncionarioLogin, error) {
	row := PostgresPool.QueryRow(ctx, `
		SELECT 
			cod_funcionario,
			nome,
			login,
			ativo
		FROM funcionarios
		WHERE login = $1
		  AND senha = $2
		  AND ativo = 'S'
	`, login, senha)

	var f models.FuncionarioLogin
	err := row.Scan(
		&f.CodFuncionario,
		&f.Nome,
		&f.Login,
		&f.Ativo,
	)

	if err != nil {
		return nil, errors.New("login ou senha inválidos")
	}

	return &f, nil
}
