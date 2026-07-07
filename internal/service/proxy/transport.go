package proxy

import (
	"net/http"
	"net/http/httputil"

	"proxy-server/internal/event"
)

type trafficTransposrt struct {
	transport    http.RoundTripper
	ed           event.AsyncDispatcher
	accountLogin string
	proxy        string
	proxyType    string
}

func newTrafficTransport(
	transport http.RoundTripper,
	ed event.AsyncDispatcher,
	accountLogin string,
	proxy string,
	proxyType string,
) *trafficTransposrt {
	return &trafficTransposrt{
		transport:    transport,
		ed:           ed,
		accountLogin: accountLogin,
		proxy:        proxy,
		proxyType:    proxyType,
	}
}

func (tt *trafficTransposrt) RoundTrip(req *http.Request) (*http.Response, error) {
	bodyBytes, _ := httputil.DumpRequestOut(req, true)

	resp, err := tt.transport.RoundTrip(req)
	if err != nil {
		return nil, err
	}

	respDump, _ := httputil.DumpResponse(resp, true)

	bytesCount := len(bodyBytes) + len(respDump)

	tt.ed.AsyncDispatch(event.NewTraffic(tt.accountLogin, tt.proxy, int64(bytesCount), tt.proxyType))

	if resp.StatusCode == http.StatusProxyAuthRequired {
		tt.ed.AsyncDispatch(event.NewRecreateProxy(tt.proxy))
	}

	return resp, nil
}
