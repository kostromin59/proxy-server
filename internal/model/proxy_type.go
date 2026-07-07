package model

import "proxy-server/internal/errs"

type ProxyType string

const (
	ProxyTypeServer   ProxyType = "server"
	ProxyTypeMobile   ProxyType = "mobile"
	ProxyTypeResident ProxyType = "resident"
)

func NewProxyType(value string) (ProxyType, error) {
	typ := ProxyType(value)
	switch typ {
	case ProxyTypeServer, ProxyTypeMobile, ProxyTypeResident:
		return typ, nil
	default:
		return "", errs.ErrInvalidProxyType
	}
}
