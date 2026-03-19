// services/usuarios_service.go
package services

import (
	"api_backend_go/models"
	"context"
	"fmt"
	"log"

	"golang.org/x/crypto/bcrypt"
)

// CreateUsuario cria um novo usuário
func CreateUsuario(u models.Usuario) (int, error) {
	ctx := context.Background()

	if u.Usuario == "" || u.Senha == "" {
		return 0, fmt.Errorf("usuário e senha são obrigatórios")
	}

	// Verifica se o nome de usuário já existe
	var exists bool
	err := PostgresPool.QueryRow(ctx,
		`SELECT EXISTS(SELECT 1 FROM usuarios WHERE usuario = $1)`, u.Usuario,
	).Scan(&exists)
	if err != nil {
		return 0, fmt.Errorf("erro ao verificar usuário: %v", err)
	}
	if exists {
		return 0, fmt.Errorf("nome de usuário '%s' já está em uso", u.Usuario)
	}

	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(u.Senha), bcrypt.DefaultCost)
	if err != nil {
		return 0, fmt.Errorf("erro ao criptografar senha: %v", err)
	}

	var codUsuario int
	err = PostgresPool.QueryRow(ctx, `
		INSERT INTO usuarios (cod_cliente, nome, usuario, senha, ativo, consumidor, acesso_web, acesso_app)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
		RETURNING cod_usuario
	`, u.CodCliente, u.Nome, u.Usuario, string(hashedPassword),
		u.Ativo, u.Consumidor, u.AcessoWeb, u.AcessoApp,
	).Scan(&codUsuario)
	if err != nil {
		log.Println("Erro ao criar usuário:", err)
		return 0, fmt.Errorf("erro ao criar usuário: %v", err)
	}

	return codUsuario, nil
}

// UpdateUsuario atualiza um usuário existente
func UpdateUsuario(u models.Usuario) error {
	ctx := context.Background()

	// Verifica se o nome de usuário já está em uso por outro usuário
	var exists bool
	err := PostgresPool.QueryRow(ctx, `
		SELECT EXISTS(SELECT 1 FROM usuarios WHERE usuario = $1 AND cod_usuario != $2)
	`, u.Usuario, u.CodUsuario).Scan(&exists)
	if err != nil {
		return fmt.Errorf("erro ao verificar usuário: %v", err)
	}
	if exists {
		return fmt.Errorf("nome de usuário '%s' já está em uso por outro usuário", u.Usuario)
	}

	// Monta query dinamicamente se a senha foi fornecida
	if u.Senha != "" {
		hashedPassword, err := bcrypt.GenerateFromPassword([]byte(u.Senha), bcrypt.DefaultCost)
		if err != nil {
			return fmt.Errorf("erro ao criptografar senha: %v", err)
		}
		_, err = PostgresPool.Exec(ctx, `
			UPDATE usuarios
			SET cod_cliente = $1, nome = $2, usuario = $3, senha = $4,
			    ativo = $5, consumidor = $6, acesso_web = $7, acesso_app = $8
			WHERE cod_usuario = $9
		`, u.CodCliente, u.Nome, u.Usuario, string(hashedPassword),
			u.Ativo, u.Consumidor, u.AcessoWeb, u.AcessoApp, u.CodUsuario)
		if err != nil {
			return fmt.Errorf("erro ao atualizar usuário: %v", err)
		}
	} else {
		_, err = PostgresPool.Exec(ctx, `
			UPDATE usuarios
			SET cod_cliente = $1, nome = $2, usuario = $3,
			    ativo = $4, consumidor = $5, acesso_web = $6, acesso_app = $7
			WHERE cod_usuario = $8
		`, u.CodCliente, u.Nome, u.Usuario,
			u.Ativo, u.Consumidor, u.AcessoWeb, u.AcessoApp, u.CodUsuario)
		if err != nil {
			return fmt.Errorf("erro ao atualizar usuário: %v", err)
		}
	}

	return nil
}

// DeleteUsuario exclui um usuário pelo ID
func DeleteUsuario(codUsuario int) error {
	ctx := context.Background()
	_, err := PostgresPool.Exec(ctx, `DELETE FROM usuarios WHERE cod_usuario = $1`, codUsuario)
	if err != nil {
		return fmt.Errorf("erro ao deletar usuário: %v", err)
	}
	return nil
}

// GetUsuarios retorna todos os usuários (sem senha)
func GetUsuarios() ([]models.Usuario, error) {
	ctx := context.Background()
	rows, err := PostgresPool.Query(ctx, `
		SELECT cod_usuario, cod_cliente, nome, usuario, ativo, consumidor, acesso_web, acesso_app
		FROM usuarios
		ORDER BY usuario
	`)
	if err != nil {
		return nil, fmt.Errorf("erro ao buscar usuários: %v", err)
	}
	defer rows.Close()

	var usuarios []models.Usuario
	for rows.Next() {
		var u models.Usuario
		err := rows.Scan(
			&u.CodUsuario, &u.CodCliente, &u.Nome, &u.Usuario,
			&u.Ativo, &u.Consumidor, &u.AcessoWeb, &u.AcessoApp,
		)
		if err != nil {
			return nil, fmt.Errorf("erro ao scanear usuário: %v", err)
		}
		usuarios = append(usuarios, u)
	}
	return usuarios, nil
}

// GetUsuarioByID retorna um usuário específico (sem senha)
func GetUsuarioByID(codUsuario int) (*models.Usuario, error) {
	ctx := context.Background()
	var u models.Usuario
	err := PostgresPool.QueryRow(ctx, `
		SELECT cod_usuario, cod_cliente, nome, usuario, ativo, consumidor, acesso_web, acesso_app
		FROM usuarios
		WHERE cod_usuario = $1
	`, codUsuario).Scan(
		&u.CodUsuario, &u.CodCliente, &u.Nome, &u.Usuario,
		&u.Ativo, &u.Consumidor, &u.AcessoWeb, &u.AcessoApp,
	)
	if err != nil {
		return nil, fmt.Errorf("erro ao buscar usuário: %v", err)
	}
	return &u, nil
}

// GetUsuariosByCliente retorna todos os usuários de um cliente específico (sem senha)
func GetUsuariosByCliente(codCliente int) ([]models.Usuario, error) {
	ctx := context.Background()
	rows, err := PostgresPool.Query(ctx, `
		SELECT cod_usuario, cod_cliente, nome, usuario, ativo, consumidor, acesso_web, acesso_app
		FROM usuarios
		WHERE cod_cliente = $1
		ORDER BY usuario
	`, codCliente)
	if err != nil {
		return nil, fmt.Errorf("erro ao buscar usuários do cliente: %v", err)
	}
	defer rows.Close()

	var usuarios []models.Usuario
	for rows.Next() {
		var u models.Usuario
		err := rows.Scan(
			&u.CodUsuario, &u.CodCliente, &u.Nome, &u.Usuario,
			&u.Ativo, &u.Consumidor, &u.AcessoWeb, &u.AcessoApp,
		)
		if err != nil {
			return nil, fmt.Errorf("erro ao scanear usuário: %v", err)
		}
		usuarios = append(usuarios, u)
	}
	return usuarios, nil
}

// AtivarUsuario ativa um usuário (define ativo = 'S')
func AtivarUsuario(codUsuario int) error {
	ctx := context.Background()
	_, err := PostgresPool.Exec(ctx, `UPDATE usuarios SET ativo='S' WHERE cod_usuario=$1`, codUsuario)
	if err != nil {
		return fmt.Errorf("erro ao ativar usuário: %v", err)
	}
	return nil
}

// DesativarUsuario desativa um usuário (define ativo = 'N')
func DesativarUsuario(codUsuario int) error {
	ctx := context.Background()
	_, err := PostgresPool.Exec(ctx, `UPDATE usuarios SET ativo='N' WHERE cod_usuario=$1`, codUsuario)
	if err != nil {
		return fmt.Errorf("erro ao desativar usuário: %v", err)
	}
	return nil
}

// ToggleStatusUsuario alterna o status ativo do usuário
func ToggleStatusUsuario(codUsuario int) (string, error) {
	ctx := context.Background()

	var ativoAtual string
	err := PostgresPool.QueryRow(ctx,
		`SELECT ativo FROM usuarios WHERE cod_usuario=$1`, codUsuario,
	).Scan(&ativoAtual)
	if err != nil {
		return "", fmt.Errorf("erro ao buscar status atual: %v", err)
	}

	novoStatus := "N"
	if ativoAtual == "N" {
		novoStatus = "S"
	}

	_, err = PostgresPool.Exec(ctx,
		`UPDATE usuarios SET ativo=$1 WHERE cod_usuario=$2`, novoStatus, codUsuario,
	)
	if err != nil {
		return "", fmt.Errorf("erro ao alternar status: %v", err)
	}
	return novoStatus, nil
}

// IsUsuarioAtivo verifica se o usuário está ativo
func IsUsuarioAtivo(codUsuario int) (bool, error) {
	ctx := context.Background()
	var ativo string
	err := PostgresPool.QueryRow(ctx,
		`SELECT ativo FROM usuarios WHERE cod_usuario=$1`, codUsuario,
	).Scan(&ativo)
	if err != nil {
		return false, fmt.Errorf("erro ao verificar status: %v", err)
	}
	return ativo == "S", nil
}

// toUsuarioClienteResponse converte um Usuario para o DTO da área do cliente
func toUsuarioClienteResponse(u models.Usuario) models.UsuarioClienteResponse {
	return models.UsuarioClienteResponse{
		CodFuncionario: u.CodUsuario,
		Nome:           u.Nome,
		Login:          u.Usuario,
		Ativo:          u.Ativo,
		Consumidor:     u.Consumidor,
		AcessoPortal:   u.AcessoWeb,
		AcessoApp:      u.AcessoApp,
	}
}

// ListarFuncionariosCliente retorna os usuários de um cliente no formato do frontend
func ListarFuncionariosCliente(codCliente int) ([]models.UsuarioClienteResponse, error) {
	usuarios, err := GetUsuariosByCliente(codCliente)
	if err != nil {
		return nil, err
	}

	resp := make([]models.UsuarioClienteResponse, len(usuarios))
	for i, u := range usuarios {
		resp[i] = toUsuarioClienteResponse(u)
	}
	return resp, nil
}

// CriarFuncionarioCliente cria um usuário vinculado ao cliente e retorna o DTO
func CriarFuncionarioCliente(codCliente int, u models.Usuario) (models.UsuarioClienteResponse, error) {
	u.CodCliente = codCliente

	codUsuario, err := CreateUsuario(u)
	if err != nil {
		return models.UsuarioClienteResponse{}, err
	}

	criado, err := GetUsuarioByID(codUsuario)
	if err != nil {
		return models.UsuarioClienteResponse{}, err
	}

	return toUsuarioClienteResponse(*criado), nil
}

// AtualizarFuncionarioCliente atualiza um usuário garantindo que pertence ao cliente do token
func AtualizarFuncionarioCliente(codCliente, codUsuario int, u models.Usuario) (models.UsuarioClienteResponse, error) {
	ctx := context.Background()

	// Garante que o usuário pertence ao cliente — evita um cliente editar usuário de outro
	var donoCodCliente int
	err := PostgresPool.QueryRow(ctx,
		`SELECT cod_cliente FROM usuarios WHERE cod_usuario = $1`, codUsuario,
	).Scan(&donoCodCliente)
	if err != nil {
		return models.UsuarioClienteResponse{}, fmt.Errorf("usuário não encontrado")
	}
	if donoCodCliente != codCliente {
		return models.UsuarioClienteResponse{}, fmt.Errorf("acesso negado")
	}

	u.CodUsuario = codUsuario
	u.CodCliente = codCliente

	if err := UpdateUsuario(u); err != nil {
		return models.UsuarioClienteResponse{}, err
	}

	atualizado, err := GetUsuarioByID(codUsuario)
	if err != nil {
		return models.UsuarioClienteResponse{}, err
	}

	return toUsuarioClienteResponse(*atualizado), nil
}

// DesativarFuncionarioCliente desativa um usuário garantindo que pertence ao cliente
func DesativarFuncionarioCliente(codCliente, codUsuario int) error {
	ctx := context.Background()

	var donoCodCliente int
	err := PostgresPool.QueryRow(ctx,
		`SELECT cod_cliente FROM usuarios WHERE cod_usuario = $1`, codUsuario,
	).Scan(&donoCodCliente)
	if err != nil {
		return fmt.Errorf("usuário não encontrado")
	}
	if donoCodCliente != codCliente {
		return fmt.Errorf("acesso negado")
	}

	return DesativarUsuario(codUsuario)
}