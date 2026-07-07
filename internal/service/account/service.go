package account

import (
	"context"
	"fmt"

	"proxy-server/internal/errs"
	"proxy-server/internal/model"

	"golang.org/x/crypto/bcrypt"
)

//go:generate go tool mockgen -destination ./tests/mock_repository_test.go -package account_test . Repository
type Repository interface {
	Create(ctx context.Context, login, hash string) (model.Account, error)
	FindByLogin(ctx context.Context, login string) (model.AccountWithHash, error)
	FindAll(ctx context.Context) ([]model.Account, error)
	Delete(ctx context.Context, login string) error
	UpdateHash(ctx context.Context, login, hash string) error
}

type service struct {
	repo Repository
}

func NewService(repo Repository) *service {
	return &service{
		repo: repo,
	}
}

func (s *service) Create(ctx context.Context, login, password string) (model.Account, error) {
	const op = "service.account.Create"

	hash, err := s.hashPassword(password)
	if err != nil {
		return model.Account{}, fmt.Errorf("%s: %w", op, err)
	}

	acc, err := s.repo.Create(ctx, login, string(hash))
	if err != nil {
		return model.Account{}, fmt.Errorf("%s: %w", op, err)
	}

	return acc, nil
}

func (s *service) Login(ctx context.Context, login, password string) (model.Account, error) {
	const op = "service.account.Login"

	acc, err := s.repo.FindByLogin(ctx, login)
	if err != nil {
		return model.Account{}, fmt.Errorf("%s: %w", op, err)
	}

	if bcrypt.CompareHashAndPassword([]byte(acc.Hash), []byte(password)) != nil {
		return model.Account{}, fmt.Errorf("%s: %w", op, errs.ErrAccountUnauthorized)
	}

	return acc.Account, nil
}

func (s *service) FindAll(ctx context.Context) ([]model.Account, error) {
	return s.repo.FindAll(ctx)
}

func (s *service) Delete(ctx context.Context, login string) error {
	return s.repo.Delete(ctx, login)
}

func (s *service) RefreshPassword(ctx context.Context, login string, password string) error {
	const op = "service.account.RefreshPassword"

	hash, err := s.hashPassword(password)
	if err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}

	if err := s.repo.UpdateHash(ctx, login, hash); err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}

	return nil
}

func (s *service) hashPassword(password string) (string, error) {
	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return "", err
	}

	return string(hash), nil
}
