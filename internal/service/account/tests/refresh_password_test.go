package account_test

import (
	"errors"
	"testing"

	"proxy-server/internal/service/account"

	"go.uber.org/mock/gomock"
)

func TestRefreshPassword(t *testing.T) {
	t.Parallel()

	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	repoMock := NewMockRepository(ctrl)

	service := account.NewService(repoMock)

	t.Run("success", func(t *testing.T) {
		repoMock.EXPECT().UpdateHash(t.Context(), "log", gomock.Any()).DoAndReturn(func(_, _, hash any) error {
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

			return nil
		})

		if err := service.RefreshPassword(t.Context(), "log", "pass"); err != nil {
			t.Errorf("unexpected error: %q", err)
		}
	})

	t.Run("repository error", func(t *testing.T) {
		expectedErr := errors.New("some err")
		repoMock.EXPECT().UpdateHash(t.Context(), "log", gomock.Any()).Return(expectedErr)

		if err := service.RefreshPassword(t.Context(), "log", "pass"); !errors.Is(err, expectedErr) {
			t.Errorf("expected error %q but got %q", expectedErr, err)
		}
	})
}
