package auth

import (
	"context"
	"errors"
	"strings"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"golang.org/x/crypto/bcrypt" // 👈 ADICIONADO
)

type AuthService struct {
	Pool *pgxpool.Pool
}

type FuncionarioAuth struct {
	CodFuncionario int
	Login          string
	Senha          string // Agora armazena o hash bcrypt
	Ativo          string
}

func (s *AuthService) FindByLogin(login string) (*FuncionarioAuth, error) {
	if s == nil || s.Pool == nil {
		return nil, errors.New("pool não disponível")
	}

	login = strings.TrimSpace(login)
	if login == "" {
		return nil, errors.New("login vazio")
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	var f FuncionarioAuth
	err := s.Pool.QueryRow(ctx, `
        SELECT
            cod_funcionario,
            COALESCE(login,''),
            COALESCE(senha,''),
            COALESCE(ativo,'N')
        FROM public.funcionarios
        WHERE login = $1
        LIMIT 1
    `, login).Scan(&f.CodFuncionario, &f.Login, &f.Senha, &f.Ativo)

	if err != nil {
		return nil, errors.New("usuário ou senha inválidos")
	}

	return &f, nil
}

// ValidatePassword agora usa bcrypt para comparar o hash com a senha fornecida
func (s *AuthService) ValidatePassword(hashedPassword, plainPassword string) error {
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
