package account_test

import (
	"errors"
	"reflect"
	"testing"
	"time"

	"proxy-server/internal/model"
	"proxy-server/internal/service/account"

	"go.uber.org/mock/gomock"
)

func TestCreate(t *testing.T) {
	t.Parallel()

	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	repoMock := NewMockRepository(ctrl)

	service := account.NewService(repoMock)

	t.Run("success", func(t *testing.T) {
		expectedAccount := model.Account{
			Login:     "log",
			CreatedAt: time.Now(),
		}
		repoMock.EXPECT().Create(t.Context(), "log", gomock.Any()).DoAndReturn(func(_, _, hash any) (model.Account, error) {
			hash, ok := hash.(string)
			if !ok {
				t.Error("expected hash to be string")
			}

			if hash == "" {
				t.Error("expeted not empty hash")
			}

			if hash == "pass" {
				t.Errorf("expeted hash not equals %q", "pass")
			}

			return expectedAccount, nil
		})

		account, err := service.Create(t.Context(), "log", "pass")
		if err != nil {
			t.Errorf("unexpected error: %q", err)
		}

		if !reflect.DeepEqual(account, expectedAccount) {
			t.Errorf("expected account %+v but got %+v", expectedAccount, account)
		}
	})

	t.Run("repository error", func(t *testing.T) {
		expectedErr := errors.New("some err")
		repoMock.EXPECT().Create(t.Context(), "log", gomock.Any()).Return(model.Account{}, expectedErr)

		if _, err := service.Create(t.Context(), "log", "pass"); !errors.Is(err, expectedErr) {
			t.Errorf("expected error %q but got %q", expectedErr, err)
		}
	})
}
