package proxymarket

import (
	"strconv"
	"time"

	"proxy-server/internal/model"
)

func proxyToModel(proxy proxy, typ model.ProxyType) (model.Proxy, error) {
	var port int
	scheme := model.ProxySchemeHTTP

	if proxy.SocksPort != "" {
		p, err := strconv.Atoi(proxy.SocksPort)
		if err != nil {
			return model.Proxy{}, err
		}
		port = p
	} else {
		p, err := strconv.Atoi(proxy.HttpPort)
		if err != nil {
			return model.Proxy{}, err
		}
		port = p
		scheme = model.ProxySchemeHTTP
	}

	expiresAt, err := time.Parse(time.DateTime, proxy.ExpiredAt)
	if err != nil {
		return model.Proxy{}, err
	}

	rotation := proxy.Comment
	if rotation == "" {
		rotation = string(model.ProxyRotationEveryRequest)
	}

	if typ == model.ProxyTypeServer {
		rotation = string(model.ProxyRotationNone)
	}

	p, err := model.NewProxy(
		string(typ),
		proxy.Country,
		rotation,
		string(model.ProxySourceProxyMarket),
		string(scheme),
		proxy.Login,
		proxy.Password,
		proxy.IP,
		uint16(port),
		expiresAt,
	)
	if err != nil {
		return model.Proxy{}, err
	}

	return p, nil
}

func proxiesToModel(proxies []proxy, typ model.ProxyType) ([]model.Proxy, error) {
	models := make([]model.Proxy, 0, len(proxies))
	for _, p := range proxies {
		proxy, err := proxyToModel(p, typ)
		if err != nil {
			return nil, err
		}

		models = append(models, proxy)
	}

	return models, nil
}
