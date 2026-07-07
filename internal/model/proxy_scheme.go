package model

import "proxy-server/internal/errs"

type ProxyScheme string

const (
	ProxySchemeHTTP   ProxyScheme = "http"
	ProxySchemeHTTPS  ProxyScheme = "https"
	ProxySchemeSOCKS5 ProxyScheme = "socks5"
)

func NewProxyScheme(value string) (ProxyScheme, error) {
	scheme := ProxyScheme(value)
	switch scheme {
	case ProxySchemeHTTP, ProxySchemeHTTPS, ProxySchemeSOCKS5:
		return scheme, nil
	default:
		return "", errs.ErrInvalidProxyScheme
	}
}
