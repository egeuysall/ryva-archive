// Package db provides database access and transaction management
package db

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/egeuysall/ryva/internal/db/waitlist"
)

// DB is the central database manager that provides access to all domain repositories
type DB struct {
	pool     *pgxpool.Pool
	Waitlist *waitlist.Queries
}

// New creates a new database manager with all domain repositories
func New(ctx context.Context, databaseURL string) (*DB, error) {
	pool, err := pgxpool.New(ctx, databaseURL)
	if err != nil {
		return nil, fmt.Errorf("failed to create connection pool: %w", err)
	}

	// Verify connection
	if err := pool.Ping(ctx); err != nil {
		pool.Close()
		return nil, fmt.Errorf("failed to ping database: %w", err)
	}

	return &DB{
		pool:     pool,
		Waitlist: waitlist.New(pool),
	}, nil
}

// Close closes the database connection pool
func (db *DB) Close() {
	db.pool.Close()
}

// Pool returns the underlying connection pool for advanced usage (transactions, etc)
func (db *DB) Pool() *pgxpool.Pool {
	return db.pool
}

// WithTx executes a function within a database transaction
// If the function returns an error, the transaction is rolled back
// Otherwise, the transaction is committed
func (db *DB) WithTx(ctx context.Context, fn func(*TxQueries) error) error {
	tx, err := db.pool.Begin(ctx)
	if err != nil {
		return fmt.Errorf("failed to begin transaction: %w", err)
	}

	defer func() {
		// Ignore error as transaction may already be committed
		//nolint:errcheck
		tx.Rollback(ctx)
	}()

	txQueries := &TxQueries{
		Waitlist: waitlist.New(tx),
	}

	if err := fn(txQueries); err != nil {
		return err
	}

	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("failed to commit transaction: %w", err)
	}

	return nil
}

// TxQueries provides access to all domain repositories within a transaction
type TxQueries struct {
	Waitlist *waitlist.Queries
}
