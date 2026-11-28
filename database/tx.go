package database

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// WithTx executes fn within an atomic database transaction.
// If pool is nil (e.g., in unit tests with mocked queriers), it invokes fn with tx = nil.
// If fn returns an error or panics, the transaction is safely rolled back.
func WithTx(ctx context.Context, pool *pgxpool.Pool, fn func(tx pgx.Tx) error) error {
	_, err := WithTxResult(ctx, pool, func(tx pgx.Tx) (struct{}, error) {
		return struct{}{}, fn(tx)
	})
	return err
}

// WithTxResult executes fn within an atomic database transaction and returns a result of generic type T.
// If pool is nil (e.g., in unit tests with mocked queriers), it invokes fn with tx = nil.
// If fn returns an error or panics, the transaction is safely rolled back.
func WithTxResult[T any](ctx context.Context, pool *pgxpool.Pool, fn func(tx pgx.Tx) (T, error)) (T, error) {
	if pool == nil {
		return fn(nil)
	}
	return execInTx(ctx, pool, pgx.TxOptions{}, nil, fn)
}

func execInTx[T any](
	ctx context.Context,
	pool *pgxpool.Pool,
	txOpts pgx.TxOptions,
	setup func(tx pgx.Tx) error,
	fn func(tx pgx.Tx) (T, error),
) (result T, err error) {
	var zero T

	tx, err := pool.BeginTx(ctx, txOpts)
	if err != nil {
		return zero, fmt.Errorf("failed to begin transaction: %w", err)
	}

	defer func() {
		if p := recover(); p != nil {
			_ = tx.Rollback(ctx)
			panic(p)
		} else if err != nil {
			_ = tx.Rollback(ctx)
		}
	}()

	if setup != nil {
		if err = setup(tx); err != nil {
			return zero, err
		}
	}

	result, err = fn(tx)
	if err != nil {
		return zero, err
	}

	if err = tx.Commit(ctx); err != nil {
		return zero, fmt.Errorf("failed to commit transaction: %w", err)
	}

	return result, nil
}
