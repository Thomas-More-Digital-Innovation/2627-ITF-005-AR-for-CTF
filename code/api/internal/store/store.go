// Package store implements booth storage with PostgreSQL.
package store

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Thomas-More-Digital-Innovation/2627-ITF-005-AR-for-CTF/code/api/internal/api"
	"github.com/Thomas-More-Digital-Innovation/2627-ITF-005-AR-for-CTF/code/api/internal/store/db"
)

// Store persists booth records in PostgreSQL.
type Store struct {
	queries *db.Queries
}

// New creates a PostgreSQL booth store.
func New(pool *pgxpool.Pool) *Store {
	return &Store{queries: db.New(pool)}
}

// ListBooths returns all booths in ID order.
func (s *Store) ListBooths(ctx context.Context) ([]api.Booth, error) {
	rows, err := s.queries.ListBooths(ctx)
	if err != nil {
		return nil, fmt.Errorf("list booths: %w", err)
	}
	booths := make([]api.Booth, 0, len(rows))
	for _, row := range rows {
		booths = append(booths, mapBooth(row))
	}
	return booths, nil
}

// GetBooth returns one booth by ID.
func (s *Store) GetBooth(ctx context.Context, id int64) (api.Booth, error) {
	row, err := s.queries.GetBooth(ctx, id)
	if errors.Is(err, pgx.ErrNoRows) {
		return api.Booth{}, api.ErrNotFound
	}
	if err != nil {
		return api.Booth{}, fmt.Errorf("get booth: %w", err)
	}
	return mapBooth(row), nil
}

// CreateBooth inserts a booth and returns its database-computed fields.
func (s *Store) CreateBooth(ctx context.Context, token string, in api.BoothInput) (api.Booth, error) {
	row, err := s.queries.CreateBooth(ctx, db.CreateBoothParams{
		Token: token, Question: in.Question, AcceptedAnswers: in.AcceptedAnswers,
		Flag: in.Flag, Presentation: in.Presentation,
	})
	if err != nil {
		return api.Booth{}, fmt.Errorf("create booth: %w", err)
	}
	return mapBooth(row), nil
}

// UpdateBooth changes a booth's editable fields.
func (s *Store) UpdateBooth(ctx context.Context, id int64, in api.BoothInput) (api.Booth, error) {
	row, err := s.queries.UpdateBooth(ctx, db.UpdateBoothParams{
		ID: id, Question: in.Question, AcceptedAnswers: in.AcceptedAnswers,
		Flag: in.Flag, Presentation: in.Presentation,
	})
	if errors.Is(err, pgx.ErrNoRows) {
		return api.Booth{}, api.ErrNotFound
	}
	if err != nil {
		return api.Booth{}, fmt.Errorf("update booth: %w", err)
	}
	return mapBooth(row), nil
}

// DeleteBooth removes a booth by ID.
func (s *Store) DeleteBooth(ctx context.Context, id int64) error {
	count, err := s.queries.DeleteBooth(ctx, id)
	if err != nil {
		return fmt.Errorf("delete booth: %w", err)
	}
	if count == 0 {
		return api.ErrNotFound
	}
	return nil
}

func mapBooth(row db.Booth) api.Booth {
	return api.Booth{
		ID: row.ID, Token: row.Token, TokenHash: row.TokenHash,
		Question: row.Question, AcceptedAnswers: row.AcceptedAnswers,
		Flag: row.Flag, Presentation: row.Presentation,
	}
}
