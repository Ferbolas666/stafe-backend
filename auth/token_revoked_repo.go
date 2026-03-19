// auth/token_revoked_repo.go
package auth

import (
    "context"
    "crypto/sha256"
    "encoding/hex"
    "errors"
    "time"

    "api_backend_go/services"
)

func tokenHashHex(token string) (string, error) {
    if token == "" {
        return "", errors.New("token vazio")
    }

    sum := sha256.Sum256([]byte(token))
    return hex.EncodeToString(sum[:]), nil
}

func RevokeToken(token string, expiresAt time.Time) error {
    pool := services.PostgresPool
    if pool == nil {
        return errors.New("PostgresPool não disponível")
    }

    h, err := tokenHashHex(token)
    if err != nil {
        return err
    }

    ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
    defer cancel()

    // Se já existir, ignora (idempotente)
    _, err = pool.Exec(ctx, `
        INSERT INTO public.auth_token_revoked (token_hash, revoked_at, expires_at)
        VALUES ($1, now(), $2)
        ON CONFLICT (token_hash) DO NOTHING
    `, h, expiresAt)

    return err
}

func IsTokenRevoked(token string) (bool, error) {
    pool := services.PostgresPool
    if pool == nil {
        return false, errors.New("PostgresPool não disponível")
    }

    h, err := tokenHashHex(token)
    if err != nil {
        return false, err
    }

    ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
    defer cancel()

    var exists bool
    err = pool.QueryRow(ctx, `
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

func CleanupExpiredRevokedTokens() (int64, error) {
    pool := services.PostgresPool
    if pool == nil {
        return 0, errors.New("PostgresPool não disponível")
    }

    ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
    defer cancel()

    tag, err := pool.Exec(ctx, `
        DELETE FROM public.auth_token_revoked
        WHERE expires_at <= now()
    `)
    if err != nil {
        return 0, err
    }

    return tag.RowsAffected(), nil
}