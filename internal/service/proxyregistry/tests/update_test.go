package proxyregistry_test

import (
	"errors"
	"fmt"
	reflect "reflect"
	"slices"
	"testing"
	"time"

	"proxy-server/internal/model"
	"proxy-server/internal/service/proxyregistry"

	"go.uber.org/mock/gomock"
)

func TestUpdate(t *testing.T) {
	t.Parallel()

	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	proxyCacheMock := NewMockProxyCache(ctrl)
	sourceMock := NewMockSource(ctrl)
	source2Mock := NewMockSource(ctrl)

	service := proxyregistry.NewService(proxyCacheMock, sourceMock, source2Mock)

	now := time.Now()

	proxiesParams := [][10]any{
		{string(model.ProxyTypeMobile), "zk", "by request", string(model.ProxySourceProxyMarket), string(model.ProxySchemeSOCKS5), "u", "pass", "localhost", uint16(2222), now.Add(24 * time.Hour)},
		{string(model.ProxyTypeResident), "us", "everyRequest", string(model.ProxySourceProxyMarket), string(model.ProxySchemeSOCKS5), "uResident", "pass", "domain.ru", uint16(2223), now.Add(24 * time.Hour)},
		{string(model.ProxyTypeResident), "ru", "everyRequest", string(model.ProxySourceProxyMarket), string(model.ProxySchemeSOCKS5), "uResident2", "pass", "domain.ru", uint16(2224), now.Add(24 * time.Hour)},
		{string(model.ProxyTypeServer), "ru", string(model.ProxyRotationNone), string(model.ProxySourceProxyMarket), string(model.ProxySchemeHTTP), "server1", "pass", "domain.ru", uint16(10000), now.Add(24 * time.Hour)},
		{string(model.ProxyTypeServer), "ru", string(model.ProxyRotationNone), string(model.ProxySourceProxyMarket), string(model.ProxySchemeHTTP), "server2", "pass", "domain.ru", uint16(10000), now.Add(24 * time.Hour)},
		{string(model.ProxyTypeServer), "us", string(model.ProxyRotationNone), string(model.ProxySourceProxyMarket), string(model.ProxySchemeHTTP), "server3", "pass", "domain.ru", uint16(10000), now.Add(24 * time.Hour)},
		{string(model.ProxyTypeServer), "ru", string(model.ProxyRotationNone), string(model.ProxySourceProxyMarket), string(model.ProxySchemeHTTP), "expired server", "pass", "domain.ru", uint16(10000), now.Add(-24 * time.Hour)},
	}

	proxies := make([]model.Proxy, 0, len(proxiesParams))

	for i, pp := range proxiesParams {
		proxy, err := model.NewProxy(
			pp[0].(string),
			pp[1].(string),
			pp[2].(string),
			pp[3].(string),
			pp[4].(string),
			pp[5].(string),
			pp[6].(string),
			pp[7].(string),
			pp[8].(uint16),
			pp[9].(time.Time),
		)
		if err != nil {
			t.Fatalf("unable to create proxy (index %d): %q", i, err.Error())
		}

		proxies = append(proxies, proxy)
	}

	sourceProxies := proxies[:4]
	source2Proxies := proxies[4:]

	t.Run("success", func(t *testing.T) {
		sourceMock.EXPECT().FindAll(t.Context()).Return(sourceProxies, nil)
		source2Mock.EXPECT().FindAll(t.Context()).Return(source2Proxies, nil)

		proxyCacheMock.EXPECT().Set(t.Context(), gomock.Any()).DoAndReturn(func(_, p any) error {
			argProxies, ok := p.([]model.Proxy)
			if !ok {
				t.Error("proxies expected to be of type []model.Proxy")
			}

			found := ProxiesToStrings(argProxies)
			expected := ProxiesToStrings(proxies[:6])

			slices.Sort(found)
			slices.Sort(expected)

			if len(found) != len(expected) {
				t.Errorf("expected len proxied %d but got %d", len(expected), len(proxies))
			}

			if !reflect.DeepEqual(found, expected) {
				t.Errorf("expeсted proxies %+v but got %+v", proxies[:6], argProxies)
			}

			return nil
		})

		if err := service.Update(t.Context()); err != nil {
			t.Errorf("unexpected error: %q", err)
		}
	})

	t.Run("source error", func(t *testing.T) {
		expectedErr := errors.New("some error")
		sourceMock.EXPECT().FindAll(t.Context()).Return(nil, expectedErr)

		if err := service.Update(t.Context()); !errors.Is(err, expectedErr) {
			t.Errorf("expected error %q but got %q", expectedErr, err)
		}
	})

	t.Run("proxy cache error", func(t *testing.T) {
		expectedErr := errors.New("some error")

		sourceMock.EXPECT().FindAll(t.Context()).Return(sourceProxies, nil)
		source2Mock.EXPECT().FindAll(t.Context()).Return(source2Proxies, nil)

		proxyCacheMock.EXPECT().Set(t.Context(), gomock.Any()).Return(expectedErr)

		if err := service.Update(t.Context()); !errors.Is(err, expectedErr) {
			t.Errorf("expected error %q but got %q", expectedErr, err)
		}
	})
}

func ProxyToString(p model.Proxy) string {
	return fmt.Sprintf("%s|%s|%s|%s|%s|%s|%s|%s|%d|%s",
		p.Type,
		p.Country,
		p.Rotation,
		p.Source,
		p.Scheme,
		p.Username,
		p.Password,
		p.Host,
		p.Port,
		p.ExpiresAt.Format(time.DateTime),
	)
}

func ProxiesToStrings(proxies []model.Proxy) []string {
	result := make([]string, len(proxies))
	for i, p := range proxies {
		result[i] = ProxyToString(p)
	}
	return result
}
