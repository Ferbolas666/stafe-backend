// auth/jwt.go
package auth

import (
	"errors"
	"os"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

// TipoUsuario distingue tokens de funcionários internos dos tokens de clientes.
type TipoUsuario string

const (
	TipoFuncionario TipoUsuario = "funcionario"
	TipoCliente     TipoUsuario = "cliente"
)

type Claims struct {
	CodFuncionario int         `json:"cod_funcionario,omitempty"`
	CodCliente     int         `json:"cod_cliente,omitempty"`
	Login          string      `json:"login"`
	Tipo           TipoUsuario `json:"tipo"`                // "funcionario" | "cliente"
	VerPreco       string      `json:"ver_preco,omitempty"` // 👈 ADICIONADO
	jwt.RegisteredClaims
}

func jwtSecret() ([]byte, error) {
	s := os.Getenv("JWT_SECRET")
	if s == "" {
		return nil, errors.New("JWT_SECRET não configurado")
	}
	return []byte(s), nil
}

// GenerateToken gera token para funcionários internos (área restrita).
func GenerateToken(codFuncionario int, login string, ttl time.Duration) (string, error) {
	secret, err := jwtSecret()
	if err != nil {
		return "", err
	}

	now := time.Now()
	claims := Claims{
		CodFuncionario: codFuncionario,
		Login:          login,
		Tipo:           TipoFuncionario,
		RegisteredClaims: jwt.RegisteredClaims{
			IssuedAt:  jwt.NewNumericDate(now),
			ExpiresAt: jwt.NewNumericDate(now.Add(ttl)),
		},
	}

	t := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return t.SignedString(secret)
}

// GenerateClienteToken gera token para clientes da Santa Fé (área do cliente).
func GenerateClienteToken(codCliente int, login, verPreco string, ttl time.Duration) (string, error) {
	secret, err := jwtSecret()
	if err != nil {
		return "", err
	}

	now := time.Now()
	claims := Claims{
		CodCliente: codCliente,
		Login:      login,
		Tipo:       TipoCliente,
		VerPreco:   verPreco, // 👈 ADICIONADO
		RegisteredClaims: jwt.RegisteredClaims{
			IssuedAt:  jwt.NewNumericDate(now),
			ExpiresAt: jwt.NewNumericDate(now.Add(ttl)),
		},
	}

	t := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return t.SignedString(secret)
}

func ParseToken(tokenStr string) (*Claims, error) {
	secret, err := jwtSecret()
	if err != nil {
		return nil, err
	}

	token, err := jwt.ParseWithClaims(tokenStr, &Claims{}, func(token *jwt.Token) (interface{}, error) {
		return secret, nil
	})
	if err != nil {
		return nil, err
	}

	claims, ok := token.Claims.(*Claims)
	if !ok || !token.Valid {
		return nil, errors.New("token inválido")
	}

	return claims, nil
}
