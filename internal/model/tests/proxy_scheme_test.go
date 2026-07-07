package model_test

import (
	"errors"
	"testing"

	"proxy-server/internal/errs"
	"proxy-server/internal/model"
)

func TestNewProxyScheme(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		desc            string
		value           string
		expectedValue   model.ProxyScheme
		expectedError   bool
		expectedErrorIs error
	}{
		{
			desc:            "http scheme",
			value:           string(model.ProxySchemeHTTP),
			expectedValue:   model.ProxySchemeHTTP,
			expectedError:   false,
			expectedErrorIs: nil,
		},
		{
			desc:            "https scheme",
			value:           string(model.ProxySchemeHTTPS),
			expectedValue:   model.ProxySchemeHTTPS,
			expectedError:   false,
			expectedErrorIs: nil,
		},
		{
			desc:            "socks5 scheme",
			value:           string(model.ProxySchemeSOCKS5),
			expectedValue:   model.ProxySchemeSOCKS5,
			expectedError:   false,
			expectedErrorIs: nil,
		},
		{
			desc:            "empty scheme",
			value:           "",
			expectedValue:   "",
			expectedError:   true,
			expectedErrorIs: errs.ErrInvalidProxyScheme,
		},
		{
			desc:            "invalid scheme",
			value:           "random",
			expectedValue:   "",
			expectedError:   true,
			expectedErrorIs: errs.ErrInvalidProxyScheme,
		},
	}
	for _, tC := range testCases {
		t.Run(tC.desc, func(t *testing.T) {
			scheme, err := model.NewProxyScheme(tC.value)
			if tC.expectedError {
				if err == nil {
					t.Error("expected error but got nil")
				}

				if tC.expectedErrorIs != nil && !errors.Is(err, tC.expectedErrorIs) {
					t.Errorf("expected error %q but got %q", tC.expectedErrorIs, err)
				}

				return
			}

			if scheme != tC.expectedValue {
				t.Errorf("expected scheme %q but got %q", tC.expectedValue, scheme)
				return
			}
		})
	}
}
