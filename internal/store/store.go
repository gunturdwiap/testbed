package store

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
)

type DBTX interface {
	ExecContext(context.Context, string, ...any) (sql.Result, error)
	PrepareContext(context.Context, string) (*sql.Stmt, error)
	QueryContext(context.Context, string, ...any) (*sql.Rows, error)
	QueryRowContext(context.Context, string, ...any) *sql.Row
}

type txKey struct{}

func withTx(ctx context.Context, tx *sql.Tx) context.Context {
	return context.WithValue(ctx, txKey{}, tx)
}

func txFromContext(ctx context.Context) (*sql.Tx, bool) {
	tx, ok := ctx.Value(txKey{}).(*sql.Tx)
	return tx, ok
}

func querier(ctx context.Context, db DBTX) DBTX {
	if tx, ok := txFromContext(ctx); ok && tx != nil {
		return tx
	}
	return db
}

type Transactor struct {
	db *sql.DB
}

func NewTransactor(db *sql.DB) *Transactor {
	return &Transactor{db: db}
}

func (t *Transactor) Run(ctx context.Context, fn func(context.Context) error) (err error) {
	if ctx == nil {
		return errors.New("tx: ctx must not be nil")
	}

	if fn == nil {
		return errors.New("tx: fn must not be nil")
	}

	if existingTx, ok := txFromContext(ctx); ok && existingTx != nil {
		return errors.New("tx: nested is not allowed")
	}

	tx, err := t.db.Begin()
	if err != nil {
		return err
	}

	defer func() {
		if p := recover(); p != nil {
			_ = tx.Rollback()
			panic(p)
		}
		if err != nil {
			if rbErr := tx.Rollback(); rbErr != nil && !errors.Is(rbErr, sql.ErrTxDone) {
				err = errors.Join(err, fmt.Errorf("tx: rollback %w", rbErr))
			}
		}
	}()

	ctx = withTx(ctx, tx)
	if err = fn(ctx); err != nil {
		return fmt.Errorf("tx: %w", err)
	}

	if err = tx.Commit(); err != nil {
		return fmt.Errorf("tx: %w", err)
	}

	return nil
}
