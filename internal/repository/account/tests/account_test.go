package account_test

import (
	"cmp"
	"errors"
	"reflect"
	"slices"
	"testing"

	"proxy-server/internal/errs"
	"proxy-server/internal/model"
	"proxy-server/internal/repository/account"
	"proxy-server/pkg/pgcontainer"

	"github.com/jackc/pgx/v5/pgxpool"
)

func TestAccountRepository(t *testing.T) {
	if testing.Short() {
		t.Skip("this is the integration test")
	}

	pgContainer := pgcontainer.New(t, pgcontainer.PGContainerConfig{
		Database: "account_repository_test",
		User:     "account_repository",
		Password: "account_repository",
	})

	pgContainer.Migrate("internal/migrations")

	pool, err := pgxpool.New(t.Context(), pgContainer.DSN())
	if err != nil {
		t.Fatalf("unable to create pgxpool: %q", err)
	}

	repo := account.NewRepository(pool)

	accounts := []model.AccountWithHash{
		{Account: model.Account{Login: "u1"}, Hash: "some hash"},
		{Account: model.Account{Login: "u2"}, Hash: "some hash2"},
		{Account: model.Account{Login: "u3"}, Hash: "some hash2"},
	}

	t.Run("find all not found", func(t *testing.T) {
		_, err := repo.FindAll(t.Context())
		if !errors.Is(err, errs.ErrAccountNotFound) {
			t.Errorf("expected error %q but got %q", errs.ErrAccountNotFound, err)
		}
	})

	t.Run("delete not found", func(t *testing.T) {
		err := repo.Delete(t.Context(), "random login")
		if !errors.Is(err, errs.ErrAccountNotFound) {
			t.Errorf("expected error %q but got %q", errs.ErrAccountNotFound, err)
		}
	})

	t.Run("update hash not found", func(t *testing.T) {
		err := repo.UpdateHash(t.Context(), "random login", "some new hash")
		if !errors.Is(err, errs.ErrAccountNotFound) {
			t.Errorf("expected error %q but got %q", errs.ErrAccountNotFound, err)
		}
	})

	for i, a := range accounts {
		account, err := repo.Create(t.Context(), a.Login, a.Hash)
		if err != nil {
			t.Fatalf("unexpected error: %q", err)
		}

		accounts[i] = model.AccountWithHash{
			Account: account,
			Hash:    a.Hash,
		}
	}

	t.Run("find all success", func(t *testing.T) {
		currentAccounts, err := repo.FindAll(t.Context())
		if err != nil {
			t.Errorf("unexpected error: %q", err)
		}

		wantAccounts := make([]model.Account, len(accounts))
		for i, a := range accounts {
			wantAccounts[i] = a.Account
		}

		slices.SortFunc(currentAccounts, func(a, b model.Account) int {
			return cmp.Compare(a.Login, b.Login)
		})
		slices.SortFunc(wantAccounts, func(a, b model.Account) int {
			return cmp.Compare(a.Login, b.Login)
		})

		if !reflect.DeepEqual(currentAccounts, wantAccounts) {
			t.Errorf("expeted accounts %+v but got %+v", wantAccounts, currentAccounts)
		}
	})

	t.Run("find by login success", func(t *testing.T) {
		account := accounts[0]

		foundAccount, err := repo.FindByLogin(t.Context(), account.Login)
		if err != nil {
			t.Errorf("unexpected error: %q", err)
		}

		if account != foundAccount {
			t.Errorf("expected account %+v but got %+v", account, foundAccount)
		}
	})

	t.Run("find by login not found", func(t *testing.T) {
		_, err := repo.FindByLogin(t.Context(), "random login")
		if !errors.Is(err, errs.ErrAccountNotFound) {
			t.Errorf("expected error %q but got %q", errs.ErrAccountNotFound, err)
		}
	})

	t.Run("update hash success", func(t *testing.T) {
		account := accounts[0]
		newHash := "some new hash"

		if err := repo.UpdateHash(t.Context(), account.Login, newHash); err != nil {
			t.Errorf("unexpected error: %q", err)
		}

		account.Hash = newHash

		foundAccount, err := repo.FindByLogin(t.Context(), account.Login)
		if err != nil {
			t.Errorf("unexpected error: %q", err)
		}

		if account != foundAccount {
			t.Errorf("expected account %+v but got %+v", account, foundAccount)
		}
	})

	t.Run("delete success", func(t *testing.T) {
		account := accounts[0]

		if err := repo.Delete(t.Context(), account.Login); err != nil {
			t.Errorf("unexpected error: %q", err)
		}

		_, err := repo.FindByLogin(t.Context(), account.Login)
		if !errors.Is(err, errs.ErrAccountNotFound) {
			t.Errorf("expected error %q but got %q", errs.ErrAccountNotFound, err)
		}
	})
}
