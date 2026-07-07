package model_test

import (
	"errors"
	"testing"
	"time"

	"proxy-server/internal/errs"
	"proxy-server/internal/model"
)

func TestNewProxy(t *testing.T) {
	t.Parallel()

	now := time.Now()
	testCases := []struct {
		desc            string
		value           [10]any
		expectedValue   model.Proxy
		expectedError   bool
		expectedErrorIs error
	}{
		{
			desc:  "server proxy",
			value: [10]any{string(model.ProxyTypeServer), "ru", string(model.ProxyRotationNone), string(model.ProxySourceProxyMarket), string(model.ProxySchemeHTTP), "u", "pass", "localhost", uint16(2222), now.Add(24 * time.Hour)},
			expectedValue: model.Proxy{
				ProxyParams: model.ProxyParams{
					Type:     model.ProxyTypeServer,
					Country:  "ru",
					Rotation: model.ProxyRotationNone,
					Source:   model.ProxySourceProxyMarket,
				},
				ProxyCredentials: model.ProxyCredentials{
					Scheme:   model.ProxySchemeHTTP,
					Username: "u",
					Password: "pass",
					Host:     "localhost",
					Port:     2222,
				},
				ExpiresAt: now.Add(24 * time.Hour),
			},
			expectedError:   false,
			expectedErrorIs: nil,
		},
		{
			desc:  "mobile proxy",
			value: [10]any{string(model.ProxyTypeMobile), "ru", "by handler", string(model.ProxySourceProxyMarket), string(model.ProxySchemeHTTPS), "u", "pass", "localhost", uint16(2222), now.Add(24 * time.Hour)},
			expectedValue: model.Proxy{
				ProxyParams: model.ProxyParams{
					Type:     model.ProxyTypeMobile,
					Country:  "ru",
					Rotation: "by handler",
					Source:   model.ProxySourceProxyMarket,
				},
				ProxyCredentials: model.ProxyCredentials{
					Scheme:   model.ProxySchemeHTTPS,
					Username: "u",
					Password: "pass",
					Host:     "localhost",
					Port:     2222,
				},
				ExpiresAt: now.Add(24 * time.Hour),
			},
			expectedError:   false,
			expectedErrorIs: nil,
		},
		{
			desc:  "resident proxy",
			value: [10]any{string(model.ProxyTypeMobile), "zk", "by request", string(model.ProxySourceProxyMarket), string(model.ProxySchemeSOCKS5), "u", "pass", "localhost", uint16(2222), now.Add(24 * time.Hour)},
			expectedValue: model.Proxy{
				ProxyParams: model.ProxyParams{
					Type:     model.ProxyTypeMobile,
					Country:  "zk",
					Rotation: "by request",
					Source:   model.ProxySourceProxyMarket,
				},
				ProxyCredentials: model.ProxyCredentials{
					Scheme:   model.ProxySchemeSOCKS5,
					Username: "u",
					Password: "pass",
					Host:     "localhost",
					Port:     2222,
				},
				ExpiresAt: now.Add(24 * time.Hour),
			},
			expectedError:   false,
			expectedErrorIs: nil,
		},
		{
			desc:  "empty password",
			value: [10]any{string(model.ProxyTypeMobile), "zk", "by request", string(model.ProxySourceProxyMarket), string(model.ProxySchemeSOCKS5), "u", "", "localhost", uint16(2222), now.Add(24 * time.Hour)},
			expectedValue: model.Proxy{
				ProxyParams: model.ProxyParams{
					Type:     model.ProxyTypeMobile,
					Country:  "zk",
					Rotation: "by request",
					Source:   model.ProxySourceProxyMarket,
				},
				ProxyCredentials: model.ProxyCredentials{
					Scheme:   model.ProxySchemeSOCKS5,
					Username: "u",
					Password: "",
					Host:     "localhost",
					Port:     2222,
				},
				ExpiresAt: now.Add(24 * time.Hour),
			},
			expectedError:   false,
			expectedErrorIs: nil,
		},
		{
			desc:  "without credentials",
			value: [10]any{string(model.ProxyTypeMobile), "zk", "by request", string(model.ProxySourceProxyMarket), string(model.ProxySchemeSOCKS5), "", "", "localhost", uint16(2222), now.Add(24 * time.Hour)},
			expectedValue: model.Proxy{
				ProxyParams: model.ProxyParams{
					Type:     model.ProxyTypeMobile,
					Country:  "zk",
					Rotation: "by request",
					Source:   model.ProxySourceProxyMarket,
				},
				ProxyCredentials: model.ProxyCredentials{
					Scheme:   model.ProxySchemeSOCKS5,
					Username: "",
					Password: "",
					Host:     "localhost",
					Port:     2222,
				},
				ExpiresAt: now.Add(24 * time.Hour),
			},
			expectedError:   false,
			expectedErrorIs: nil,
		},
		{
			desc:  "expired proxy",
			value: [10]any{string(model.ProxyTypeMobile), "zk", "by request", string(model.ProxySourceProxyMarket), string(model.ProxySchemeSOCKS5), "", "", "localhost", uint16(2222), now.Add(-24 * time.Hour)},
			expectedValue: model.Proxy{
				ProxyParams: model.ProxyParams{
					Type:     model.ProxyTypeMobile,
					Country:  "zk",
					Rotation: "by request",
					Source:   model.ProxySourceProxyMarket,
				},
				ProxyCredentials: model.ProxyCredentials{
					Scheme:   model.ProxySchemeSOCKS5,
					Username: "",
					Password: "",
					Host:     "localhost",
					Port:     2222,
				},
				ExpiresAt: now.Add(-24 * time.Hour),
			},
			expectedError:   false,
			expectedErrorIs: nil,
		},
		{
			desc:            "zero port",
			value:           [10]any{string(model.ProxyTypeServer), "ru", string(model.ProxyRotationNone), string(model.ProxySourceProxyMarket), string(model.ProxySchemeHTTP), "u", "pass", "localhost", uint16(0), now.Add(24 * time.Hour)},
			expectedValue:   model.Proxy{},
			expectedError:   true,
			expectedErrorIs: errs.ErrInvalidProxyPort,
		},
		{
			desc:            "empty country",
			value:           [10]any{string(model.ProxyTypeServer), "", string(model.ProxyRotationNone), string(model.ProxySourceProxyMarket), string(model.ProxySchemeHTTP), "u", "pass", "localhost", uint16(2222), now.Add(24 * time.Hour)},
			expectedValue:   model.Proxy{},
			expectedError:   true,
			expectedErrorIs: errs.ErrInvalidProxyCountry,
		},
		{
			desc:            "server proxy with rotation",
			value:           [10]any{string(model.ProxyTypeServer), "ru", "some rotation", string(model.ProxySourceProxyMarket), string(model.ProxySchemeHTTP), "u", "pass", "localhost", uint16(2222), now.Add(24 * time.Hour)},
			expectedValue:   model.Proxy{},
			expectedError:   true,
			expectedErrorIs: errs.ErrInvalidProxyRotation,
		},
		{
			desc:            "server proxy with empty rotation",
			value:           [10]any{string(model.ProxyTypeServer), "ru", "", string(model.ProxySourceProxyMarket), string(model.ProxySchemeHTTP), "u", "pass", "localhost", uint16(2222), now.Add(24 * time.Hour)},
			expectedValue:   model.Proxy{},
			expectedError:   true,
			expectedErrorIs: errs.ErrInvalidProxyRotation,
		},
		{
			desc:            "empty rotation for non-server proxy",
			value:           [10]any{string(model.ProxyTypeMobile), "ru", "", string(model.ProxySourceProxyMarket), string(model.ProxySchemeHTTP), "u", "pass", "localhost", uint16(2222), now.Add(24 * time.Hour)},
			expectedValue:   model.Proxy{},
			expectedError:   true,
			expectedErrorIs: errs.ErrInvalidProxyRotation,
		},
		{
			desc:            "invalid type",
			value:           [10]any{"invalid type", "ru", "", string(model.ProxySourceProxyMarket), string(model.ProxySchemeHTTP), "u", "pass", "localhost", uint16(2222), now.Add(24 * time.Hour)},
			expectedValue:   model.Proxy{},
			expectedError:   true,
			expectedErrorIs: errs.ErrInvalidProxyType,
		},
		{
			desc:            "invalid source",
			value:           [10]any{string(model.ProxyTypeServer), "ru", "", "invalid source", string(model.ProxySchemeHTTP), "u", "pass", "localhost", uint16(2222), now.Add(24 * time.Hour)},
			expectedValue:   model.Proxy{},
			expectedError:   true,
			expectedErrorIs: errs.ErrInvalidProxySource,
		},
		{
			desc:            "invalid scheme",
			value:           [10]any{string(model.ProxyTypeServer), "ru", string(model.ProxyRotationNone), string(model.ProxySourceProxyMarket), "unknown scheme", "u", "pass", "localhost", uint16(0), now.Add(24 * time.Hour)},
			expectedValue:   model.Proxy{},
			expectedError:   true,
			expectedErrorIs: errs.ErrInvalidProxyScheme,
		},
		{
			desc:            "username is empty when password is set",
			value:           [10]any{string(model.ProxyTypeServer), "ru", string(model.ProxyRotationNone), string(model.ProxySourceProxyMarket), string(model.ProxySchemeHTTP), "", "pass", "localhost", uint16(2222), now.Add(24 * time.Hour)},
			expectedValue:   model.Proxy{},
			expectedError:   true,
			expectedErrorIs: errs.ErrInvalidProxyCredentials,
		},
	}
	for _, tC := range testCases {
		t.Run(tC.desc, func(t *testing.T) {
			proxy, err := model.NewProxy(
				tC.value[0].(string),
				tC.value[1].(string),
				tC.value[2].(string),
				tC.value[3].(string),
				tC.value[4].(string),
				tC.value[5].(string),
				tC.value[6].(string),
				tC.value[7].(string),
				tC.value[8].(uint16),
				tC.value[9].(time.Time),
			)
			if tC.expectedError {
				if err == nil {
					t.Error("expected error but got nil")
				}

				if tC.expectedErrorIs != nil && !errors.Is(err, tC.expectedErrorIs) {
					t.Errorf("expected error %q but got %q", tC.expectedErrorIs, err)
				}

				return
			}

			if proxy != tC.expectedValue {
				t.Errorf("expected proxy %+v but got %+v", tC.expectedValue, proxy)
				return
			}
		})
	}
}

func TestProxyURL(t *testing.T) {
	t.Parallel()

	now := time.Now()

	testCases := []struct {
		desc            string
		value           [10]any
		expectedValue   string
		expectedError   bool
		expectedErrorIs error
	}{
		{
			desc:            "http localhost with username and password",
			value:           [10]any{string(model.ProxyTypeServer), "ru", string(model.ProxyRotationNone), string(model.ProxySourceProxyMarket), string(model.ProxySchemeHTTP), "u", "pass", "localhost", uint16(2222), now.Add(24 * time.Hour)},
			expectedValue:   "http://u:pass@localhost:2222",
			expectedError:   false,
			expectedErrorIs: nil,
		},
		{
			desc:            "http domain with username and password",
			value:           [10]any{string(model.ProxyTypeServer), "ru", string(model.ProxyRotationNone), string(model.ProxySourceProxyMarket), string(model.ProxySchemeHTTP), "u", "pass", "sub.domain.ru", uint16(1111), now.Add(24 * time.Hour)},
			expectedValue:   "http://u:pass@sub.domain.ru:1111",
			expectedError:   false,
			expectedErrorIs: nil,
		},
		{
			desc:            "without password",
			value:           [10]any{string(model.ProxyTypeServer), "ru", string(model.ProxyRotationNone), string(model.ProxySourceProxyMarket), string(model.ProxySchemeHTTP), "u", "", "sub.domain.ru", uint16(1111), now.Add(24 * time.Hour)},
			expectedValue:   "http://u@sub.domain.ru:1111",
			expectedError:   false,
			expectedErrorIs: nil,
		},
		{
			desc:            "without credentials",
			value:           [10]any{string(model.ProxyTypeServer), "ru", string(model.ProxyRotationNone), string(model.ProxySourceProxyMarket), string(model.ProxySchemeHTTP), "", "", "sub.domain.ru", uint16(1111), now.Add(24 * time.Hour)},
			expectedValue:   "http://sub.domain.ru:1111",
			expectedError:   false,
			expectedErrorIs: nil,
		},
		{
			desc:            "https domain with username and password",
			value:           [10]any{string(model.ProxyTypeMobile), "zk", "by handler", string(model.ProxySourceProxyMarket), string(model.ProxySchemeHTTPS), "u", "pass", "sub.domain.ru", uint16(1111), now.Add(24 * time.Hour)},
			expectedValue:   "https://u:pass@sub.domain.ru:1111",
			expectedError:   false,
			expectedErrorIs: nil,
		},
		{
			desc:            "https domain without password",
			value:           [10]any{string(model.ProxyTypeMobile), "zk", "by handler", string(model.ProxySourceProxyMarket), string(model.ProxySchemeHTTPS), "u", "", "sub.domain.ru", uint16(1111), now.Add(24 * time.Hour)},
			expectedValue:   "https://u@sub.domain.ru:1111",
			expectedError:   false,
			expectedErrorIs: nil,
		},
		{
			desc:            "https domain without credentials",
			value:           [10]any{string(model.ProxyTypeMobile), "zk", "by handler", string(model.ProxySourceProxyMarket), string(model.ProxySchemeHTTPS), "", "", "sub.domain.ru", uint16(1111), now.Add(24 * time.Hour)},
			expectedValue:   "https://sub.domain.ru:1111",
			expectedError:   false,
			expectedErrorIs: nil,
		},
		{
			desc:            "socks5 domain with username and password",
			value:           [10]any{string(model.ProxyTypeResident), "us", "every request", string(model.ProxySourceProxyMarket), string(model.ProxySchemeSOCKS5), "u", "pass", "sub.domain.ru", uint16(1111), now.Add(24 * time.Hour)},
			expectedValue:   "socks5://u:pass@sub.domain.ru:1111",
			expectedError:   false,
			expectedErrorIs: nil,
		},
		{
			desc:            "socks5 domain without password",
			value:           [10]any{string(model.ProxyTypeResident), "us", "every request", string(model.ProxySourceProxyMarket), string(model.ProxySchemeSOCKS5), "u", "", "sub.domain.ru", uint16(1111), now.Add(24 * time.Hour)},
			expectedValue:   "socks5://u@sub.domain.ru:1111",
			expectedError:   false,
			expectedErrorIs: nil,
		},
		{
			desc:            "socks5 domain without credentials",
			value:           [10]any{string(model.ProxyTypeResident), "us", "every request", string(model.ProxySourceProxyMarket), string(model.ProxySchemeSOCKS5), "", "", "sub.domain.ru", uint16(1111), now.Add(24 * time.Hour)},
			expectedValue:   "socks5://sub.domain.ru:1111",
			expectedError:   false,
			expectedErrorIs: nil,
		},
	}
	for _, tC := range testCases {
		t.Run(tC.desc, func(t *testing.T) {
			proxy, err := model.NewProxy(
				tC.value[0].(string),
				tC.value[1].(string),
				tC.value[2].(string),
				tC.value[3].(string),
				tC.value[4].(string),
				tC.value[5].(string),
				tC.value[6].(string),
				tC.value[7].(string),
				tC.value[8].(uint16),
				tC.value[9].(time.Time),
			)
			if err != nil {
				t.Fatalf("unable to create proxy: %q", err)
			}
			u, err := proxy.URL()
			if err != nil {
				t.Errorf("unexpected error: %q", err)
				return
			}

			s := u.String()
			if s != tC.expectedValue {
				t.Errorf("expected proxy %q but got %q", tC.expectedValue, s)
				return
			}
		})
	}
}
