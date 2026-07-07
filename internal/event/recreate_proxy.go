package event

const RecreateProxyName = "recreateProxy"

type RecreateProxy struct {
	Event
	Proxy string `json:"proxy,omitempty"`
}

func NewRecreateProxy(proxy string) RecreateProxy {
	return RecreateProxy{
		Event: NewEvent(RecreateProxyName),
		Proxy: proxy,
	}
}
