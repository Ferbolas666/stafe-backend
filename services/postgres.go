package services

import (
	"context"
    "fmt"
	"log"
    "os"
    "time"

	"github.com/jackc/pgx/v5/pgxpool"
)

var PostgresPool *pgxpool.Pool

func ConnectPostgres() error {
	log.Println("Iniciando conexão com Postgres...")

    url := os.Getenv("DATABASE_URL")
    if url == "" {
        host := getenv("DB_HOST", "127.0.0.1")
        port := getenv("DB_PORT", "5432")
        user := getenv("DB_USER", "postgres")
        pass := os.Getenv("DB_PASSWORD")
        name := getenv("DB_NAME", "postgres")
        ssl := getenv("DB_SSLMODE", "prefer")

        if pass == "" {
            return fmt.Errorf("DB_PASSWORD não informado e DATABASE_URL não definido")
        }

        url = fmt.Sprintf(
            "postgres://%s:%s@%s:%s/%s?sslmode=%s",
            user, pass, host, port, name, ssl,
        )
    }

    ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
    defer cancel()

	config, err := pgxpool.ParseConfig(url)
	if err != nil {
		return err
	}

	pool, err := pgxpool.NewWithConfig(ctx, config)
	if err != nil {
		return err
	}

	log.Println("Pool criada, testando Ping...")

	if err := pool.Ping(ctx); err != nil {
        pool.Close()
		return err
	}

	log.Println("🔥🔥 Conectado ao Postgres! 🔥🔥")
	PostgresPool = pool
	return nil
}

func getenv(key, def string) string {
    v := os.Getenv(key)
    if v == "" {
        return def
    }
    return v
}
