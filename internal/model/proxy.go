package model

import (
	"fmt"
	"net/url"
	"time"

	"proxy-server/internal/errs"
)

type ProxyParams struct {
	Type     ProxyType
	Country  string
	Rotation ProxyRotation
	Source   ProxySource
}

type ProxyCredentials struct {
	Scheme   ProxyScheme
	Username string
	Password string
	Host     string
	Port     uint16
}

type Proxy struct {
	ProxyParams
	ProxyCredentials

	ExpiresAt time.Time
}

func NewProxy(
	typ string, country string, rotation string, source string,
	scheme string, username string, password string, host string, port uint16,
	expiresAt time.Time,
) (Proxy, error) {
	typeValue, err := NewProxyType(typ)
	if err != nil {
		return Proxy{}, err
	}

	sourceValue, err := NewProxySource(source)
	if err != nil {
		return Proxy{}, err
	}

	if country == "" {
		return Proxy{}, errs.ErrInvalidProxyCountry
	}

	if rotation == "" {
		return Proxy{}, fmt.Errorf("%w: rotation is empty", errs.ErrInvalidProxyRotation)
	}

	proxyRotation := ProxyRotation(rotation)

	if typeValue == ProxyTypeServer && proxyRotation != ProxyRotationNone {
		return Proxy{}, fmt.Errorf("%w: rotation must be %q for server proxy", errs.ErrInvalidProxyRotation, ProxyRotationNone)
	}

	params := ProxyParams{
		Type:     typeValue,
		Country:  country,
		Rotation: proxyRotation,
		Source:   sourceValue,
	}

	schemeValue, err := NewProxyScheme(scheme)
	if err != nil {
		return Proxy{}, err
	}

	if port == 0 {
		return Proxy{}, fmt.Errorf("%w: port must be greater than 0", errs.ErrInvalidProxyPort)
	}

	if password != "" && username == "" {
		return Proxy{}, fmt.Errorf("%w: username is empty when password is set", errs.ErrInvalidProxyCredentials)
	}

	creds := ProxyCredentials{
		Scheme:   schemeValue,
		Username: username,
		Password: password,
		Host:     host,
		Port:     port,
	}

	proxy := Proxy{
		ProxyParams:      params,
		ProxyCredentials: creds,
		ExpiresAt:        expiresAt,
	}

	return proxy, nil
}

func (p *Proxy) URL() (*url.URL, error) {
	u, err := url.Parse(fmt.Sprintf("%s://%s:%d", p.Scheme, p.Host, p.Port))
	if err != nil {
		return nil, err
	}

	var userInfo *url.Userinfo
	switch {
	case p.Username != "" && p.Password != "":
		userInfo = url.UserPassword(p.Username, p.Password)
	case p.Username != "":
		userInfo = url.User(p.Username)
	}

	u.User = userInfo

	return u, nil
}

func (p *Proxy) IsExpired() bool {
	return p.ExpiresAt.Before(time.Now())
}
