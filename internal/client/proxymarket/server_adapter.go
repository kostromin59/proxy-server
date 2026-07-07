package proxymarket

import (
	"context"
	"fmt"
	"log/slog"
	"net/http"
	"sync"
	"time"

	"proxy-server/internal/model"
	"ptooling" // Можно найти в репозитории https://github.com/kostromin59/ptooling
)

type ServerAdapter struct {
	client *client
}

func NewServerAdapter(apiKey, baseURL string) (*ServerAdapter, error) {
	c, err := newClient(apiKey, baseURL)
	if err != nil {
		return nil, err
	}

	return &ServerAdapter{
		client: c,
	}, nil
}

func (sa *ServerAdapter) FindAll(ctx context.Context) ([]model.Proxy, error) {
	const op = "proxymarket.ServerAdapter.FindAll"

	log := slog.With(slog.String("op", op))

	p, err := sa.client.getServerProxy(ctx)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}

	proxies, err := proxiesToModel(p, model.ProxyTypeServer)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}

	mu := new(sync.Mutex)
	pingProxies := make([]model.Proxy, 0, len(proxies))

	wp := ptooling.NewWorkerPool()
	wp.Start()

	for _, p := range proxies {
		wp.Add(func() {
			log := log.With(slog.String("host", p.Host), slog.Int("port", int(p.Port)))

			u, err := p.URL()
			if err != nil {
				log.Error("unable to get proxy as URL", slog.String("err", err.Error()))
				return
			}

			req, err := http.NewRequestWithContext(ctx, http.MethodGet, "https://httpbin.org/ip", nil)
			if err != nil {
				log.Error("unable to build request for ping", slog.String("err", err.Error()))
				return
			}

			c := &http.Client{
				Transport: &http.Transport{
					Proxy: http.ProxyURL(u),
				},
				Timeout: 15 * time.Second,
			}

			resp, err := c.Do(req)
			if err != nil {
				log.Error("unable to make request for ping", slog.String("err", err.Error()))
				return
			}

			if (resp.StatusCode >= 200 && resp.StatusCode < 300) || resp.StatusCode >= 500 {
				mu.Lock()
				pingProxies = append(pingProxies, p)
				mu.Unlock()
			} else {
				log.Warn("invalid response status code while pinging proxy", slog.Int("statusCode", resp.StatusCode))
			}
		})
	}

	wp.StopAndWait()

	return pingProxies, nil
}
