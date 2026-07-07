package model_test

import (
	"errors"
	"testing"

	"proxy-server/internal/errs"
	"proxy-server/internal/model"
)

func TestNewProxyType(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		desc            string
		value           string
		expectedValue   model.ProxyType
		expectedError   bool
		expectedErrorIs error
	}{
		{
			desc:            "proxy server type",
			value:           string(model.ProxyTypeServer),
			expectedValue:   model.ProxyTypeServer,
			expectedError:   false,
			expectedErrorIs: nil,
		},
		{
			desc:            "proxy mobile type",
			value:           string(model.ProxyTypeServer),
			expectedValue:   model.ProxyTypeServer,
			expectedError:   false,
			expectedErrorIs: nil,
		},
		{
			desc:            "proxy resident type",
			value:           string(model.ProxyTypeServer),
			expectedValue:   model.ProxyTypeServer,
			expectedError:   false,
			expectedErrorIs: nil,
		},
		{
			desc:            "empty type",
			value:           "",
			expectedValue:   "",
			expectedError:   true,
			expectedErrorIs: errs.ErrInvalidProxyType,
		},
		{
			desc:            "invalid type",
			value:           "random",
			expectedValue:   "",
			expectedError:   true,
			expectedErrorIs: errs.ErrInvalidProxyType,
		},
	}
	for _, tC := range testCases {
		t.Run(tC.desc, func(t *testing.T) {
			typ, err := model.NewProxyType(tC.value)
			if tC.expectedError {
				if err == nil {
					t.Error("expected error but got nil")
				}

				if tC.expectedErrorIs != nil && !errors.Is(err, tC.expectedErrorIs) {
					t.Errorf("expected error %q but got %q", tC.expectedErrorIs, err)
				}

				return
			}

			if typ != tC.expectedValue {
				t.Errorf("expected type %q but got %q", tC.expectedValue, typ)
				return
			}
		})
	}
}
