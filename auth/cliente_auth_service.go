// auth/cliente_auth_service.go
package auth

import (
	"context"
	"errors"
	"strings"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"golang.org/x/crypto/bcrypt"
)

type ClienteAuthService struct {
	Pool *pgxpool.Pool
}

type ClienteAuth struct {
	CodCliente        int
	Usuario           string
	Senha             string // hash bcrypt
	Ativo             string
	AcessoApp         string
	ParametroVerPreco string // vem da tabela clientes (após consulta)
}

// FindByUsuario busca primeiro na tabela usuarios, depois na clientes.
// Para usuários da tabela usuarios, após obter o cod_cliente, consulta a tabela clientes para pegar o parametro_verpreco.
// Para usuários da tabela clientes, já obtém diretamente.
func (s *ClienteAuthService) FindByUsuario(usuario string) (*ClienteAuth, error) {
	if s == nil || s.Pool == nil {
		return nil, errors.New("pool não disponível")
	}

	usuario = strings.TrimSpace(usuario)
	if usuario == "" {
		return nil, errors.New("usuário vazio")
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	var c ClienteAuth

	// 1. Tenta na tabela usuarios
	err := s.Pool.QueryRow(ctx, `
		SELECT
			u.cod_cliente,
			u.usuario,
			u.senha,
			u.ativo,
			u.acesso_app
		FROM public.usuarios u
		WHERE u.usuario = $1
		LIMIT 1
	`, usuario).Scan(&c.CodCliente, &c.Usuario, &c.Senha, &c.Ativo, &c.AcessoApp)

	if err == nil {
		// Usuário encontrado na tabela usuarios: busca o parametro_verpreco na tabela clientes
		var verPreco string
		err = s.Pool.QueryRow(ctx, `
            SELECT COALESCE(parametro_verpreco, '1')
            FROM public.clientes
            WHERE cod_cliente = $1
        `, c.CodCliente).Scan(&verPreco)
		if err != nil {
			// Se não encontrar o cliente (improvável), assume '1' como padrão
			verPreco = "1"
		}
		c.ParametroVerPreco = verPreco
		return &c, nil
	}

	// 2. Se não encontrou, tenta na tabela clientes (usuário master)
	err = s.Pool.QueryRow(ctx, `
        SELECT
            cod_cliente,
            usuario,
            senha,
            ativo,
            COALESCE(parametro_verpreco, '1') as parametro_verpreco
        FROM public.clientes
        WHERE usuario = $1
        LIMIT 1
    `, usuario).Scan(&c.CodCliente, &c.Usuario, &c.Senha, &c.Ativo, &c.ParametroVerPreco)

	if err != nil {
		return nil, errors.New("usuário ou senha inválidos")
	}

	return &c, nil
}

func (s *ClienteAuthService) ValidatePassword(hashedPassword, plainPassword string) error {
	if hashedPassword == "" {
		return errors.New("usuário sem senha cadastrada")
	}
	// Compara o hash armazenado com a senha em texto
	err := bcrypt.CompareHashAndPassword([]byte(hashedPassword), []byte(plainPassword))
	if err != nil {
		return errors.New("usuário ou senha inválidos")
	}
	return nil
}
