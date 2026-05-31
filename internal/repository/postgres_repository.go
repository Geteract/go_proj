package repository

import (
	"context"
	"database/sql"
	"fmt"
)

type IPostgresRepository interface {
	SaveTestContent(ctx context.Context, content string) error
	Ping(ctx context.Context) error
}

type PostgresRepository struct {
	db *sql.DB
}

func NewPostgresRepository(db *sql.DB) *PostgresRepository {
	return &PostgresRepository{
		db: db,
	}
}

func (r *PostgresRepository) SaveTestContent(ctx context.Context, content string) error {
	query := `INSERT INTO test_items (content) VALUES ($1)`
	_, err := r.db.ExecContext(ctx, query, content)
	if err != nil {
		return fmt.Errorf("failed to save test content: %w", err)
	}
	return nil
}

func (r *PostgresRepository) Ping(ctx context.Context) error {
	return r.db.PingContext(ctx)
}
