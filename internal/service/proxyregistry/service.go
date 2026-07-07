package proxyregistry

import (
	"context"
	"fmt"

	"proxy-server/internal/model"
)

//go:generate go tool mockgen -destination ./tests/mock_proxy_cache_test.go -package proxyregistry_test . ProxyCache
type ProxyCache interface {
	Set(context.Context, []model.Proxy) error
	FindAll(context.Context, model.ProxyParams) ([]model.Proxy, error)
	Next(context.Context, model.ProxyParams) (model.Proxy, error)
}

//go:generate go tool mockgen -destination ./tests/mock_source_test.go -package proxyregistry_test . Source
type Source interface {
	FindAll(context.Context) ([]model.Proxy, error)
}

type service struct {
	proxyCache ProxyCache
	sources    []Source
}

func NewService(proxyCache ProxyCache, sources ...Source) *service {
	return &service{
		proxyCache: proxyCache,
		sources:    sources,
	}
}

func (s *service) Update(ctx context.Context) error {
	const op = "proxyregistry.service.Update"

	proxies := make([]model.Proxy, 0)

	for _, src := range s.sources {
		srcProxies, err := src.FindAll(ctx)
		if err != nil {
			return fmt.Errorf("%s: %w", op, err)
		}

		for _, srcProxy := range srcProxies {
			if srcProxy.IsExpired() {
				continue
			}

			proxies = append(proxies, srcProxy)
		}
	}

	if err := s.proxyCache.Set(ctx, proxies); err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}

	return nil
}

func (s *service) TakeNext(ctx context.Context, filters model.ProxyParams) (model.Proxy, error) {
	return s.proxyCache.Next(ctx, filters)
}

func (s *service) FindAll(ctx context.Context, filters model.ProxyParams) ([]model.Proxy, error) {
	return s.proxyCache.FindAll(ctx, filters)
}
