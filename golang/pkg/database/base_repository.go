package database

import (
	"context"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

// Querier — общий интерфейс для Pool и Tx.
// Позволяет выполнять запросы как напрямую, так и внутри транзакции.
type Querier interface {
	Exec(ctx context.Context, sql string, arguments ...any) (pgconn.CommandTag, error)
	Query(ctx context.Context, sql string, args ...any) (pgx.Rows, error)
	QueryRow(ctx context.Context, sql string, args ...any) pgx.Row
}

type BaseRepository struct {
	pool *pgxpool.Pool
}

func NewBaseRepository(pool *pgxpool.Pool) *BaseRepository {
	return &BaseRepository{pool: pool}
}

func (b *BaseRepository) Pool() *pgxpool.Pool {
	return b.pool
}

// WithTx запускает транзакцию и передает её в коллбэк.
// Если коллбэк вернет ошибку, транзакция откатится (Rollback).
func (b *BaseRepository) WithTx(ctx context.Context, fn func(Querier) error) error {
	// Начинаем транзакцию
	tx, err := b.pool.Begin(ctx)
	if err != nil {
		return err
	}

	// Отложенный откат. Если Commit пройдет успешно, Rollback просто вернет ошибку,
	// которую мы проигнорируем (транзакция уже закрыта).
	defer tx.Rollback(ctx)

	// Выполняем бизнес-логику внутри транзакции
	if err = fn(tx); err != nil {
		return err // Транзакция откатится через defer
	}

	// Фиксируем изменения
	return tx.Commit(ctx)
}
