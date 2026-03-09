package postgres

import (
	"context"
	"kukus888/squadron/v2/models"

	"github.com/jackc/pgx/v5/pgxpool"
)

type PostgresAdapter struct {
	pool *pgxpool.Pool
}

// Connects to a database using the provided connection string
func NewPostgresDatabase(dsn string) (models.Storer, error) {
	err := AutoMigrate(dsn)
	if err != nil {
		return nil, err
	}
	pool, err := pgxpool.New(context.Background(), dsn)
	if err != nil {
		return nil, err
	}
	return &PostgresAdapter{pool: pool}, nil
}
