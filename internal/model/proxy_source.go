package model

import "proxy-server/internal/errs"

type ProxySource string

const (
	ProxySourceProxyMarket ProxySource = "proxy_market"
)

func NewProxySource(value string) (ProxySource, error) {
	source := ProxySource(value)
	switch source {
	case ProxySourceProxyMarket:
		return source, nil
	default:
		return "", errs.ErrInvalidProxySource
	}
}
