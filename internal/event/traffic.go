package event

const TrafficName = "traffic"

type Traffic struct {
	Event
	Account    string `json:"account,omitempty"`
	ProxyType  string `json:"proxy_type,omitempty"`
	Proxy      string `json:"proxy,omitempty"`
	BytesCount int64  `json:"bytes_count,omitempty"`
}

func NewTraffic(account, proxy string, bytesCount int64, proxyType string) Traffic {
	return Traffic{
		Event:      NewEvent(TrafficName),
		Account:    account,
		Proxy:      proxy,
		BytesCount: bytesCount,
		ProxyType:  proxyType,
	}
}
