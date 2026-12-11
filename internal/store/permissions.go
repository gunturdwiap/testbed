package store

import (
	"context"
	"database/sql"
	"time"

	"github.com/gunturdwiap/testbed/internal/models"
	"github.com/lib/pq"
)

type PermissionStore struct {
	db DBTX
}

func NewPermission(db *sql.DB) *PermissionStore {
	return &PermissionStore{db: db}
}

func (s *PermissionStore) GetAllForUser(ctx context.Context, userID int64) (models.Permissions, error) {
	query := `
		SELECT permissions.code
		FROM permissions
		INNER JOIN users_permissions ON users_permissions.permission_id = permissions.id
		INNER JOIN users ON users.id = users_permissions.user_id
		WHERE users.id = $1
	`

	ctx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()
	rows, err := querier(ctx, s.db).QueryContext(ctx, query, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var permissions models.Permissions
	for rows.Next() {
		var permission models.Permission
		err = rows.Scan(&permission)
		if err != nil {
			return nil, err
		}

		permissions = append(permissions, permission)
	}

	if err = rows.Err(); err != nil {
		return nil, err
	}

	return permissions, nil
}

func (s *PermissionStore) AddForUser(ctx context.Context, userID int64, codes ...models.Permission) error {
	query := `
		INSERT INTO users_permissions (user_id, permission_id)
		SELECT $1, permissions.id FROM permissions
		WHERE permissions.code = ANY($2)
	`

	ctx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()

	_, err := querier(ctx, s.db).ExecContext(ctx, query, userID, pq.Array(codes))

	return err
}
