package proxyregistry

import (
	"proxy-server/internal/model"
)

func RecordToProxy(r Record) (model.Proxy, error) {
	return model.NewProxy(
		r.Type, r.Country, r.Rotation, r.Source,
		r.Scheme, r.Username, r.Password, r.Host, r.Port,
		r.ExpiresAt,
	)
}

func RecordsToProxies(records []Record) ([]model.Proxy, error) {
	proxies := make([]model.Proxy, len(records))
	for i, record := range records {
		proxy, err := model.NewProxy(
			record.Type, record.Country, record.Rotation, record.Source,
			record.Scheme, record.Username, record.Password, record.Host, record.Port,
			record.ExpiresAt,
		)
		if err != nil {
			return nil, err
		}

		proxies[i] = proxy
	}

	return proxies, nil
}

func ProxyToRecord(p model.Proxy) Record {
	return Record{
		Type:      string(p.Type),
		Country:   p.Country,
		Rotation:  string(p.Rotation),
		Source:    string(p.Source),
		Scheme:    string(p.Scheme),
		Username:  p.Username,
		Password:  p.Password,
		Host:      p.Host,
		Port:      p.Port,
		ExpiresAt: p.ExpiresAt,
	}
}
