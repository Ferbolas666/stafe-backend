// services/db_getter.go

package services

import "github.com/jackc/pgx/v5/pgxpool"

func GetPool() *pgxpool.Pool {
    return PostgresPool
}