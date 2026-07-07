package event

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"time"

	"proxy-server/internal/errs"
	"proxy-server/internal/model"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

type repository struct {
	pool *pgxpool.Pool
}

func NewRepository(pool *pgxpool.Pool) *repository {
	return &repository{
		pool: pool,
	}
}

func (r *repository) Create(ctx context.Context, dto model.CreateEventDTO) error {
	const op = "repository.event.Create"

	log := slog.With(slog.String("op", op))

	tx, err := r.pool.BeginTx(ctx, pgx.TxOptions{
		IsoLevel:   pgx.ReadCommitted,
		AccessMode: pgx.ReadWrite,
	})
	if err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}
	defer func() {
		if err := tx.Rollback(ctx); err != nil && !errors.Is(err, pgx.ErrTxClosed) {
			log.Error("unable to rollback transaction", slog.String("err", err.Error()))
		}
	}()

	if _, err := tx.Exec(ctx, `INSERT INTO events (id, name, date, data) VALUES ($1, $2, $3, $4)`, dto.ID, dto.Name, dto.Date, dto.Data); err != nil {
		pgErr, ok := errors.AsType[*pgconn.PgError](err)
		if ok && pgErr.Code == "23505" {
			return fmt.Errorf("%s: %w", op, errs.ErrEventAlreadyExists)
		}

		return fmt.Errorf("%s: %w", op, err)
	}

	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}

	return nil
}

func (r *repository) TrafficByAccounts(ctx context.Context, proxyType model.ProxyType, dateFrom, dateTo time.Time) (map[string]float64, error) {
	const op = "repository.event.TrafficByAccounts"

	log := slog.With(slog.String("op", op))

	tx, err := r.pool.BeginTx(ctx, pgx.TxOptions{
		IsoLevel:   pgx.ReadCommitted,
		AccessMode: pgx.ReadOnly,
	})
	if err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}
	defer func() {
		if err := tx.Rollback(ctx); err != nil && !errors.Is(err, pgx.ErrTxClosed) {
			log.Error("unable to rollback transaction", slog.String("err", err.Error()))
		}
	}()

	m := make(map[string]float64)
	rows, err := tx.Query(ctx, `SELECT 
			data->>'account' AS account,
			SUM((data->>'bytes_count')::bigint) / 1024 / 1024 / 1024 AS total_bytes_count
		FROM events
		WHERE created_at BETWEEN $1 AND $2
			AND data->>'proxy_type' = $3
		GROUP BY data->>'account'`,
		dateFrom, dateTo, proxyType)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}
	defer rows.Close()

	for rows.Next() {
		var account string
		var bytesCount float64
		if err := rows.Scan(&account, &bytesCount); err != nil {
			return nil, fmt.Errorf("%s: %w", op, err)
		}

		m[account] = bytesCount
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}

	return m, nil
}
