package proxyregistry_test

import (
	"errors"
	"fmt"
	"reflect"
	"slices"
	"testing"
	"time"

	"proxy-server/internal/errs"
	"proxy-server/internal/model"
	"proxy-server/internal/repository/proxyregistry"
	"proxy-server/pkg/rediscontainer"

	"github.com/redis/go-redis/v9"
)

func TestProxyRegistryRepository(t *testing.T) {
	if testing.Short() {
		t.Skip("this is the integration test")
	}

	redisContainer := rediscontainer.New(t)
	client := redis.NewClient(&redis.Options{
		Addr: redisContainer.Addr(),
	})

	if err := client.Ping(t.Context()).Err(); err != nil {
		t.Fatalf("cannot ping redis: %q", err)
	}

	repo := proxyregistry.NewRepository(client)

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

	t.Run("find all not found error", func(t *testing.T) {
		if _, err := repo.FindAll(t.Context(), model.ProxyParams{}); !errors.Is(err, errs.ErrProxyNotFound) {
			t.Errorf("expeted error %q but got %q", errs.ErrProxyNotFound, err)
		}
	})

	t.Run("next not found error", func(t *testing.T) {
		if _, err := repo.Next(t.Context(), model.ProxyParams{}); !errors.Is(err, errs.ErrProxyNotFound) {
			t.Errorf("expeted error %q but got %q", errs.ErrProxyNotFound, err)
		}
	})

	if err := repo.Set(t.Context(), proxies); err != nil {
		t.Fatalf("unable to set proxies: %q", err)
	}

	t.Run("find all", func(t *testing.T) {
		foundProxies, err := repo.FindAll(t.Context(), model.ProxyParams{})
		if err != nil {
			t.Errorf("unexpected error: %q", err)
		}

		expectedProxies := proxies[:6]

		found := ProxiesToStrings(foundProxies)
		expected := ProxiesToStrings(expectedProxies)

		slices.Sort(found)
		slices.Sort(expected)

		if !reflect.DeepEqual(found, expected) {
			t.Errorf("expeted proxies %+v but got %+v", expectedProxies, foundProxies)
		}
	})

	t.Run("find all server proxy", func(t *testing.T) {
		foundProxies, err := repo.FindAll(t.Context(), model.ProxyParams{
			Type: model.ProxyTypeServer,
		})
		if err != nil {
			t.Errorf("unexpected error: %q", err)
		}

		expectedProxies := proxies[3:6]

		found := ProxiesToStrings(foundProxies)
		expected := ProxiesToStrings(expectedProxies)

		slices.Sort(found)
		slices.Sort(expected)

		if !reflect.DeepEqual(found, expected) {
			t.Errorf("expeted proxies %+v but got %+v", expectedProxies, foundProxies)
		}
	})

	t.Run("find all mobile proxy", func(t *testing.T) {
		foundProxies, err := repo.FindAll(t.Context(), model.ProxyParams{
			Type: model.ProxyTypeMobile,
		})
		if err != nil {
			t.Errorf("unexpected error: %q", err)
		}

		expectedProxies := proxies[0:1]

		found := ProxiesToStrings(foundProxies)
		expected := ProxiesToStrings(expectedProxies)

		slices.Sort(found)
		slices.Sort(expected)

		if !reflect.DeepEqual(found, expected) {
			t.Errorf("expeted proxies %+v but got %+v", expectedProxies, foundProxies)
		}
	})

	t.Run("find all resident proxy", func(t *testing.T) {
		foundProxies, err := repo.FindAll(t.Context(), model.ProxyParams{
			Type: model.ProxyTypeResident,
		})
		if err != nil {
			t.Errorf("unexpected error: %q", err)
		}

		expectedProxies := proxies[1:3]

		found := ProxiesToStrings(foundProxies)
		expected := ProxiesToStrings(expectedProxies)

		slices.Sort(found)
		slices.Sort(expected)

		if !reflect.DeepEqual(found, expected) {
			t.Errorf("expeted proxies %+v but got %+v", expectedProxies, foundProxies)
		}
	})

	t.Run("find all ru proxy", func(t *testing.T) {
		foundProxies, err := repo.FindAll(t.Context(), model.ProxyParams{
			Country: "ru",
		})
		if err != nil {
			t.Errorf("unexpected error: %q", err)
		}

		expectedProxies := proxies[2:5]

		found := ProxiesToStrings(foundProxies)
		expected := ProxiesToStrings(expectedProxies)

		slices.Sort(found)
		slices.Sort(expected)

		if !reflect.DeepEqual(found, expected) {
			t.Errorf("expeted proxies %+v but got %+v", expectedProxies, foundProxies)
		}
	})

	t.Run("find all everyRequest rotation proxy", func(t *testing.T) {
		foundProxies, err := repo.FindAll(t.Context(), model.ProxyParams{
			Rotation: "everyRequest",
		})
		if err != nil {
			t.Errorf("unexpected error: %q", err)
		}

		expectedProxies := proxies[1:3]

		found := ProxiesToStrings(foundProxies)
		expected := ProxiesToStrings(expectedProxies)

		slices.Sort(found)
		slices.Sort(expected)

		if !reflect.DeepEqual(found, expected) {
			t.Errorf("expeted proxies %+v but got %+v", expectedProxies, foundProxies)
		}
	})

	t.Run("find all ru servers proxy", func(t *testing.T) {
		foundProxies, err := repo.FindAll(t.Context(), model.ProxyParams{
			Type:    model.ProxyTypeServer,
			Country: "ru",
		})
		if err != nil {
			t.Errorf("unexpected error: %q", err)
		}

		expectedProxies := proxies[3:5]

		found := ProxiesToStrings(foundProxies)
		expected := ProxiesToStrings(expectedProxies)

		slices.Sort(found)
		slices.Sort(expected)

		if !reflect.DeepEqual(found, expected) {
			t.Errorf("expeted proxies %+v but got %+v", expectedProxies, foundProxies)
		}
	})

	t.Run("round robin next servers ru proxy", func(t *testing.T) {
		expectedProxies := proxies[3:5]

		for _, ep := range expectedProxies {
			p, err := repo.Next(t.Context(), model.ProxyParams{
				Type:    model.ProxyTypeServer,
				Country: "ru",
			})
			if err != nil {
				t.Errorf("unexpected error: %q", err)
			}

			if ProxyToString(p) != ProxyToString(ep) {
				t.Errorf("expected proxy %+v but got %+v", ep, p)
			}
		}

		// The second loop
		for _, ep := range expectedProxies {
			p, err := repo.Next(t.Context(), model.ProxyParams{
				Type:    model.ProxyTypeServer,
				Country: "ru",
			})
			if err != nil {
				t.Errorf("unexpected error: %q", err)
			}

			if ProxyToString(p) != ProxyToString(ep) {
				t.Errorf("expected proxy %+v but got %+v", ep, p)
			}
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
