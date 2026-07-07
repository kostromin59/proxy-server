package account

import (
	"context"
	"errors"
	"fmt"
	"log/slog"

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

func (r *repository) Create(ctx context.Context, login, hash string) (model.Account, error) {
	const op = "repository.account.Create"

	log := slog.With(slog.String("op", op))

	tx, err := r.pool.BeginTx(ctx, pgx.TxOptions{
		IsoLevel:   pgx.ReadCommitted,
		AccessMode: pgx.ReadWrite,
	})
	if err != nil {
		return model.Account{}, fmt.Errorf("%s: %w", op, err)
	}
	defer func() {
		if err := tx.Rollback(ctx); err != nil && !errors.Is(err, pgx.ErrTxClosed) {
			log.Error("unable to rollback transaction", slog.String("err", err.Error()))
		}
	}()

	record := Record{
		Login: login,
		Hash:  hash,
	}

	row := tx.QueryRow(ctx, `INSERT INTO accounts(login, hash) VALUES ($1, $2) RETURNING created_at`, login, hash)
	if err := row.Scan(&record.CreatedAt); err != nil {
		if pgErr, ok := errors.AsType[*pgconn.PgError](err); ok && pgErr.Code == "23505" {
			return model.Account{}, fmt.Errorf("%s: %w", op, errs.ErrAccountAlreadyExists)
		}

		return model.Account{}, fmt.Errorf("%s: %w", op, err)
	}

	if err := tx.Commit(ctx); err != nil {
		return model.Account{}, fmt.Errorf("%s: %w", op, err)
	}

	return RecordToAccount(record), nil
}

func (r *repository) FindByLogin(ctx context.Context, login string) (model.AccountWithHash, error) {
	const op = "repository.account.FindByLogin"

	log := slog.With(slog.String("op", op))

	tx, err := r.pool.BeginTx(ctx, pgx.TxOptions{
		IsoLevel:   pgx.ReadCommitted,
		AccessMode: pgx.ReadOnly,
	})
	if err != nil {
		return model.AccountWithHash{}, fmt.Errorf("%s: %w", op, err)
	}
	defer func() {
		if err := tx.Rollback(ctx); err != nil && !errors.Is(err, pgx.ErrTxClosed) {
			log.Error("unable to rollback transaction", slog.String("err", err.Error()))
		}
	}()

	var record Record
	row := tx.QueryRow(ctx, `SELECT login, hash, created_at FROM accounts WHERE login = $1`, login)
	if err := row.Scan(&record.Login, &record.Hash, &record.CreatedAt); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return model.AccountWithHash{}, fmt.Errorf("%s: %w", op, errs.ErrAccountNotFound)
		}

		return model.AccountWithHash{}, fmt.Errorf("%s: %w", op, err)
	}

	return RecordToAccountWithHash(record), nil
}

func (r *repository) FindAll(ctx context.Context) ([]model.Account, error) {
	const op = "repository.account.FindAll"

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

	rows, err := tx.Query(ctx, `SELECT login, hash, created_at FROM accounts`)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, fmt.Errorf("%s: %w", op, errs.ErrAccountNotFound)
		}

		return nil, fmt.Errorf("%s: %w", op, err)
	}

	records, err := pgx.CollectRows(rows, pgx.RowToStructByName[Record])
	if err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}

	if len(records) == 0 {
		return nil, fmt.Errorf("%s: %w", op, errs.ErrAccountNotFound)
	}

	return RecordsToAccounts(records), nil
}

func (r *repository) Delete(ctx context.Context, login string) error {
	const op = "repository.account.Delete"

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

	tag, err := tx.Exec(ctx, `DELETE FROM accounts WHERE login = $1`, login)
	if err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}

	if tag.RowsAffected() == 0 {
		return fmt.Errorf("%s: %w", op, errs.ErrAccountNotFound)
	}

	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}

	return nil
}

func (r *repository) UpdateHash(ctx context.Context, login, hash string) error {
	const op = "repository.account.UpdateHash"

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

	tag, err := tx.Exec(ctx, `UPDATE accounts SET hash = $1 WHERE login = $2`, hash, login)
	if err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}

	if tag.RowsAffected() == 0 {
		return fmt.Errorf("%s: %w", op, errs.ErrAccountNotFound)
	}

	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}

	return nil
}
