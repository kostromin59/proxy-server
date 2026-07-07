package traffic

import (
	"net/http"
	"time"

	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promhttp"
)

type metric struct {
	registry   *prometheus.Registry
	bytesCount *prometheus.CounterVec
}

func New(registry *prometheus.Registry) (*metric, error) {
	m := &metric{
		registry: registry,
		bytesCount: prometheus.NewCounterVec(
			prometheus.CounterOpts{
				Name: "bytes_count",
			},
			[]string{"account", "proxy", "timestamp"},
		),
	}

	if err := m.registry.Register(m.bytesCount); err != nil {
		return nil, err
	}

	return m, nil
}

func (m *metric) Add(bytesCount int64, account, proxy string, timestamp time.Time) {
	m.bytesCount.WithLabelValues(account, proxy, timestamp.Format(time.DateTime)).Add(float64(bytesCount))
}

func (m *metric) Handler() http.Handler {
	return promhttp.HandlerFor(m.registry, promhttp.HandlerOpts{})
}
