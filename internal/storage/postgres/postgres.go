package postgres

import (
	"context"
	"errors"
	"fmt"
	"module_3/internal/storage"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Storage struct {
	pool *pgxpool.Pool
}

func New(ctx context.Context, databaseURL string) (*Storage, error) {
	const op = "storage.postgres.New"

	pool, err := pgxpool.New(ctx, databaseURL)
	if err != nil {
		return nil, fmt.Errorf("%s: connect to db: %w", op, err)
	}

	if err := pool.Ping(ctx); err != nil {
		return nil, fmt.Errorf("%s: ping db: %w", op, err)
	}

	_, err = pool.Exec(ctx, `
		CREATE TABLE IF NOT EXISTS url(
			id SERIAL PRIMARY KEY,
			alias TEXT NOT NULL UNIQUE,
			url TEXT NOT NULL,
			created_at TIMESTAMP DEFAULT NOW()
		);
		CREATE INDEX IF NOT EXISTS idx_alias ON url(alias);
	`)
	if err != nil {
		return nil, fmt.Errorf("%s: create table: %w", op, err)
	}

	return &Storage{pool: pool}, nil
}

func (s *Storage) SaveURL(ctx context.Context, urlToSave string, alias string) (int64, error) {
	const op = "storage.postgres.SaveURL"

	var id int64
	err := s.pool.QueryRow(
		ctx,
		"INSERT INTO url(url, alias) VALUES($1, $2) RETURNING id",
		urlToSave,
		alias,
	).Scan(&id)
	if err != nil {
		var pgErr *pgconn.PgError
		// 23505 — код ошибки unique_violation в PostgreSQL
		if errors.As(err, &pgErr) && pgErr.Code == "23505" {
			return 0, fmt.Errorf("%s: %w", op, storage.ErrURLExists)
		}
		return 0, fmt.Errorf("%s: %w", op, err)
	}

	return id, nil
}

func (s *Storage) GetURL(ctx context.Context, alias string) (string, error) {
	const op = "storage.postgres.GetURL"

	var resURL string
	err := s.pool.QueryRow(
		ctx,
		"SELECT url FROM url WHERE alias = $1",
		alias,
	).Scan(&resURL)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return "", storage.ErrURLNotFound
		}
		return "", fmt.Errorf("%s: %w", op, err)
	}

	return resURL, nil
}

func (s *Storage) DeleteURL(ctx context.Context, alias string) (int64, error) {
	const op = "storage.postgres.DeleteURL"

	cmdTag, err := s.pool.Exec(
		ctx,
		"DELETE FROM url WHERE alias = $1",
		alias,
	)
	if err != nil {
		return 0, fmt.Errorf("%s: %w", op, err)
	}

	rowsAffected := cmdTag.RowsAffected()
	if rowsAffected == 0 {
		return 0, storage.ErrURLNotFound
	}

	return rowsAffected, nil
}

func (s *Storage) UpdateURL(ctx context.Context, alias string, newURL string) error {
	const op = "storage.postgres.UpdateURL"

	cmdTag, err := s.pool.Exec(
		ctx,
		"UPDATE url SET url = $1 WHERE alias = $2",
		newURL,
		alias,
	)
	if err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}

	if cmdTag.RowsAffected() == 0 {
		return storage.ErrURLNotFound
	}

	return nil
}

func (s *Storage) Close() {
	s.pool.Close()
}
