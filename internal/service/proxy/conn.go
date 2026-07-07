package proxy

import (
	"net"

	"proxy-server/internal/event"
)

type TrafficConn struct {
	net.Conn
	ed           event.AsyncDispatcher
	accountLogin string
	proxy        string
	proxyType    string
}

func NewTrafficConn(
	conn net.Conn,
	ed event.AsyncDispatcher,
	accountLogin string,
	proxy string,
	proxyType string,
) *TrafficConn {
	return &TrafficConn{
		Conn:         conn,
		ed:           ed,
		accountLogin: accountLogin,
		proxy:        proxy,
		proxyType:    proxyType,
	}
}

func (tc *TrafficConn) Read(b []byte) (n int, err error) {
	n, err = tc.Conn.Read(b)

	tc.ed.AsyncDispatch(event.NewTraffic(tc.accountLogin, tc.proxy, int64(n), tc.proxyType))

	return n, err
}

func (tc *TrafficConn) Write(b []byte) (n int, err error) {
	n, err = tc.Conn.Write(b)

	tc.ed.AsyncDispatch(event.NewTraffic(tc.accountLogin, tc.proxy, int64(n), tc.proxyType))

	return n, err
}
