package model_test

import (
	"errors"
	"testing"

	"proxy-server/internal/errs"
	"proxy-server/internal/model"
)

func TestNewProxySource(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		desc            string
		value           string
		expectedValue   model.ProxySource
		expectedError   bool
		expectedErrorIs error
	}{
		{
			desc:            "proxy market source",
			value:           string(model.ProxySourceProxyMarket),
			expectedValue:   model.ProxySourceProxyMarket,
			expectedError:   false,
			expectedErrorIs: nil,
		},
		{
			desc:            "empty source",
			value:           "",
			expectedValue:   "",
			expectedError:   true,
			expectedErrorIs: errs.ErrInvalidProxySource,
		},
		{
			desc:            "invalid source",
			value:           "random",
			expectedValue:   "",
			expectedError:   true,
			expectedErrorIs: errs.ErrInvalidProxySource,
		},
	}
	for _, tC := range testCases {
		t.Run(tC.desc, func(t *testing.T) {
			source, err := model.NewProxySource(tC.value)
			if tC.expectedError {
				if err == nil {
					t.Error("expected error but got nil")
				}

				if tC.expectedErrorIs != nil && !errors.Is(err, tC.expectedErrorIs) {
					t.Errorf("expected error %q but got %q", tC.expectedErrorIs, err)
				}

				return
			}

			if source != tC.expectedValue {
				t.Errorf("expected source %q but got %q", tC.expectedValue, source)
				return
			}
		})
	}
}
