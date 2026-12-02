package store

import (
	"context"
	"database/sql"
	"errors"
	"time"

	"github.com/gunturdwiap/tempe/internal/model"
)

type UserStore struct {
	db DBTX
}

func NewUser(db *sql.DB) *UserStore {
	return &UserStore{db: db}
}

func (us *UserStore) Get(ctx context.Context, id int64) (*model.User, error) {
	query := `
		SELECT id, created_at, name, email, password_hash, activated, version
		FROM users
		WHERE id = $1
	`

	ctx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()

	var user model.User
	err := querier(ctx, us.db).QueryRowContext(ctx, query, id).Scan(
		&user.ID,
		&user.CreatedAt,
		&user.Name,
		&user.Email,
		&user.Password.Hash,
		&user.Activated,
		&user.Version,
	)

	if err != nil {
		switch {
		case errors.Is(err, sql.ErrNoRows):
			return nil, model.ErrRecordNotFound
		default:
			return nil, err
		}
	}

	return &user, nil
}
