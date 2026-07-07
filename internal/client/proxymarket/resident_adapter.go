package proxymarket

import (
	"context"
	"fmt"

	"proxy-server/internal/model"
)

type ResidentAdapter struct {
	client *client
}

func NewResidentAdapter(apiKey, baseURL string) (*ResidentAdapter, error) {
	c, err := newClient(apiKey, baseURL)
	if err != nil {
		return nil, err
	}

	return &ResidentAdapter{
		client: c,
	}, nil
}

func (ra *ResidentAdapter) FindAll(ctx context.Context) ([]model.Proxy, error) {
	const op = "proxymarket.ResidentAdapter.FindAll"

	p, err := ra.client.getResidentProxy(ctx)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}

	proxies, err := proxiesToModel(p, model.ProxyTypeResident)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}

	return proxies, nil
}
