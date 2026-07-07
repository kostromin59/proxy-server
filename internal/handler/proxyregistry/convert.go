package proxyregistry

import "proxy-server/internal/model"

func ProxyToDTO(proxy model.Proxy) (DTO, error) {
	u, err := proxy.URL()
	if err != nil {
		return DTO{}, err
	}

	dto := DTO{
		Type:     string(proxy.Type),
		Country:  proxy.Country,
		Rotation: string(proxy.Rotation),
		Source:   string(proxy.Source),
		Proxy:    u.String(),
	}

	return dto, nil
}

func ProxiesToDTO(proxies []model.Proxy) ([]DTO, error) {
	dtos := make([]DTO, len(proxies))

	for i, p := range proxies {
		dto, err := ProxyToDTO(p)
		if err != nil {
			return nil, err
		}

		dtos[i] = dto
	}

	return dtos, nil
}
