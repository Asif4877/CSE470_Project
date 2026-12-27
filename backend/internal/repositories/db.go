package repositories

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

// DBTX is implemented by both *pgxpool.Pool and pgx.Tx. Repository helpers that
// must work inside or outside a transaction (for example inserting a
// notification in the same transaction as a status change) accept a DBTX.
type DBTX interface {
	Exec(ctx context.Context, sql string, arguments ...any) (pgconn.CommandTag, error)
	Query(ctx context.Context, sql string, args ...any) (pgx.Rows, error)
	QueryRow(ctx context.Context, sql string, args ...any) pgx.Row
}

// WithTx runs fn inside a transaction. It commits when fn returns nil and rolls
// back otherwise.
func WithTx(ctx context.Context, pool *pgxpool.Pool, fn func(tx pgx.Tx) error) error {
	tx, err := pool.Begin(ctx)
	if err != nil {
		return fmt.Errorf("begin transaction: %w", err)
	}

	defer func() { _ = tx.Rollback(ctx) }() // no-op after a successful commit

	if err := fn(tx); err != nil {
		return err
	}

	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("commit transaction: %w", err)
	}

	return nil
}

// SetActor records who performs the following changes in this transaction. The
// database audit triggers (application_status_history, job_status_history) read
// these transaction-local settings. source must be one of the
// status_change_source enum values: candidate, recruiter, admin or system.
func SetActor(ctx context.Context, tx pgx.Tx, actorID string, source string) error {
	_, err := tx.Exec(ctx,
		`SELECT set_config('app.actor_id', $1, true),
		        set_config('app.change_source', $2, true)`,
		actorID, source,
	)
	if err != nil {
		return fmt.Errorf("set audit actor: %w", err)
	}

	return nil
}
