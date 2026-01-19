package database

import (
	"context"
	"fmt"
	"time"

	_ "github.com/jackc/pgx/v5/stdlib" // драйвер PostgreSQL
	"github.com/jmoiron/sqlx"
)

// NewPostgresDB создает подключение к PostgreSQL
func NewPostgresDB(connectionString string) (*sqlx.DB, error) {
	// 1. Открываем соединение
	db, err := sqlx.Connect("pgx", connectionString)
	if err != nil {
		return nil, fmt.Errorf("failed to connect to database: %w", err)
	}

	// 2. Настраиваем connection pool
	db.SetMaxOpenConns(25)                 // максимум открытых соединений
	db.SetMaxIdleConns(5)                  // максимум idle соединений
	db.SetConnMaxLifetime(5 * time.Minute) // время жизни соединения

	// 3. Проверяем подключение
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := db.PingContext(ctx); err != nil {
		return nil, fmt.Errorf("failed to ping database: %w", err)
	}

	return db, nil
}
