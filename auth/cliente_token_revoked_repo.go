package auth

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

type ClienteTokenRevokedRepo struct {
	pool *pgxpool.Pool
}

func NewClienteTokenRevokedRepo(pool *pgxpool.Pool) *ClienteTokenRevokedRepo {
	return &ClienteTokenRevokedRepo{pool: pool}
}

func (r *ClienteTokenRevokedRepo) RevokeToken(token string, expiresAt time.Time) error {
	if r.pool == nil {
		return errors.New("pool não disponível")
	}

	h, err := clienteTokenHashHex(token)
	if err != nil {
		return err
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	_, err = r.pool.Exec(ctx, `
        INSERT INTO public.auth_token_revoked (token_hash, revoked_at, expires_at)
        VALUES ($1, now(), $2)
        ON CONFLICT (token_hash) DO NOTHING
    `, h, expiresAt)

	return err
}

func (r *ClienteTokenRevokedRepo) IsTokenRevoked(token string) (bool, error) {
	if r.pool == nil {
		return false, errors.New("pool não disponível")
	}

	h, err := clienteTokenHashHex(token)
	if err != nil {
		return false, err
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	var exists bool
	err = r.pool.QueryRow(ctx, `
        SELECT EXISTS(
            SELECT 1
            FROM public.auth_token_revoked
            WHERE token_hash = $1
              AND expires_at > now()
        )
    `, h).Scan(&exists)

	if err != nil {
		return false, err
	}

	return exists, nil
}

func (r *ClienteTokenRevokedRepo) CleanupExpired() (int64, error) {
	if r.pool == nil {
		return 0, errors.New("pool não disponível")
	}

	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()

	tag, err := r.pool.Exec(ctx, `
        DELETE FROM public.auth_token_revoked
        WHERE expires_at <= now()
    `)
	if err != nil {
		return 0, err
	}

	return tag.RowsAffected(), nil
}

// Função auxiliar (cópia da original, mas com nome específico)
func clienteTokenHashHex(token string) (string, error) {
	if token == "" {
		return "", errors.New("token vazio")
	}
	sum := sha256.Sum256([]byte(token))
	return hex.EncodeToString(sum[:]), nil
}
