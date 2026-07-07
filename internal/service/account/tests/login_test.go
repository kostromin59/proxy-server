package account_test

import (
	"errors"
	"reflect"
	"testing"
	"time"

	"proxy-server/internal/errs"
	"proxy-server/internal/model"
	"proxy-server/internal/service/account"

	"go.uber.org/mock/gomock"
)

func TestLogin(t *testing.T) {
	t.Parallel()

	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	repoMock := NewMockRepository(ctrl)

	service := account.NewService(repoMock)

	t.Run("success", func(t *testing.T) {
		expectedAccount := model.AccountWithHash{
			Account: model.Account{
				Login:     "log",
				CreatedAt: time.Now(),
			},
			Hash: "$2a$10$NZNKFoUOhDkgNnMEEx8MGefZqMbGay2r/CrT2VRgYf2XvmN/j9A5m",
		}
		repoMock.EXPECT().FindByLogin(t.Context(), "log").Return(expectedAccount, nil)

		account, err := service.Login(t.Context(), "log", "pass")
		if err != nil {
			t.Errorf("unexpected error: %q", err)
		}

		if !reflect.DeepEqual(account, expectedAccount.Account) {
			t.Errorf("expected account %+v but got %+v", expectedAccount.Account, account)
		}
	})

	t.Run("invalid password", func(t *testing.T) {
		expectedAccount := model.AccountWithHash{
			Account: model.Account{
				Login:     "log",
				CreatedAt: time.Now(),
			},
			Hash: "random hash",
		}
		repoMock.EXPECT().FindByLogin(t.Context(), "log").Return(expectedAccount, nil)

		if _, err := service.Login(t.Context(), "log", "pass"); !errors.Is(err, errs.ErrAccountUnauthorized) {
			t.Errorf("expected error %q but got %q", errs.ErrAccountUnauthorized, err)
		}
	})

	t.Run("repository error", func(t *testing.T) {
		expectedErr := errors.New("some err")
		repoMock.EXPECT().FindByLogin(t.Context(), "log").Return(model.AccountWithHash{}, expectedErr)

		if _, err := service.Login(t.Context(), "log", "pass"); !errors.Is(err, expectedErr) {
			t.Errorf("expected error %q but got %q", expectedErr, err)
		}
	})
}
