package store

import (
	"context"
	"database/sql"
	"time"

	"github.com/gunturdwiap/testbed/internal/models"
)

type TokenStore struct {
	db DBTX
}

func NewToken(db *sql.DB) *TokenStore {
	return &TokenStore{db: db}
}

func (s *TokenStore) Insert(ctx context.Context, token *models.Token) error {
	query := `
		INSERT INTO tokens (hash, user_id, expiry, scope)
		VALUES ($1, $2, $3, $4)
	`

	args := []any{token.Hash, token.UserID, token.Expiry, token.Scope}
	ctx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()

	_, err := querier(ctx, s.db).ExecContext(ctx, query, args...)
	return err
}

func (s *TokenStore) DeleteAllForUser(ctx context.Context, scope models.TokenScope, userID int64) error {
	query := `
		DELETE FROM tokens
		WHERE scope = $1 AND user_id = $2
	`

	ctx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()

	_, err := querier(ctx, s.db).ExecContext(ctx, query, scope, userID)
	return err
}

func (s *TokenStore) DeleteByHash(ctx context.Context, scope models.TokenScope, hash []byte) error {
	query := `
		DELETE FROM tokens
		WHERE scope = $1 AND user_id = $2
	`

	ctx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()

	_, err := querier(ctx, s.db).ExecContext(ctx, query, scope, hash)
	return err
}
