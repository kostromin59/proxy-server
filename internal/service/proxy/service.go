package proxy

import (
	"bufio"
	"context"
	"encoding/base64"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net"
	"net/http"
	"strings"
	"sync"
	"time"

	"proxy-server/internal/errs"
	"proxy-server/internal/event"
	"proxy-server/internal/model"

	"golang.org/x/net/proxy"
)

//go:generate go tool mockgen -destination ./tests/mock_proxy_registry_test.go -package proxy_test . ProxyRegistry
type ProxyRegistry interface {
	FindAll(ctx context.Context, filters model.ProxyParams) ([]model.Proxy, error)
	TakeNext(ctx context.Context, filters model.ProxyParams) (model.Proxy, error)
}

type service struct {
	ed            event.AsyncDispatcher
	proxyRegistry ProxyRegistry
}

func NewService(ed event.AsyncDispatcher, proxyRegistry ProxyRegistry) *service {
	return &service{
		ed:            ed,
		proxyRegistry: proxyRegistry,
	}
}

func (s *service) FindAll(ctx context.Context, filters model.ProxyParams) ([]model.Proxy, error) {
	return s.proxyRegistry.FindAll(ctx, filters)
}

func (s *service) Request(ctx context.Context, login string, filters model.ProxyParams, req *http.Request) (resp *http.Response, respErr error) {
	const op = "proxy.service.Request"

	for range 3 {
		resp, respErr = s.request(ctx, login, filters, req)
		if respErr != nil {
			continue
		}

		if resp.StatusCode >= http.StatusBadRequest {
			continue
		}

		break
	}
	if respErr != nil {
		return nil, fmt.Errorf("%s: %w", op, respErr)
	}

	return resp, nil
}

func (s *service) request(ctx context.Context, login string, filters model.ProxyParams, req *http.Request) (*http.Response, error) {
	proxy, err := s.proxyRegistry.TakeNext(ctx, filters)
	if err != nil {
		return nil, err
	}

	proxyURL, err := proxy.URL()
	if err != nil {
		return nil, err
	}

	req = req.WithContext(ctx)

	t := &http.Transport{
		Proxy: http.ProxyURL(proxyURL),
	}

	tt := newTrafficTransport(t, s.ed, login, proxyURL.String(), string(proxy.Type))

	c := &http.Client{
		Transport: tt,
		Timeout:   1 * time.Minute,
	}

	resp, err := c.Do(req)

	if resp.StatusCode == http.StatusProxyAuthRequired {
		slog.Warn(fmt.Sprintf("407 статус код: %s", proxyURL.String()), slog.Bool("go_notify", true))
	}

	return resp, err
}

func (s *service) RequestTunnel(ctx context.Context, login string, filters model.ProxyParams, r *http.Request, clientConn net.Conn) (tunnelErr error) {
	handleTunnel := func() error {
		proxy, err := s.proxyRegistry.TakeNext(ctx, filters)
		if err != nil {
			return err
		}

		switch proxy.Scheme {
		case model.ProxySchemeHTTP, model.ProxySchemeHTTPS:
			return s.httpTunnel(ctx, login, proxy, r, clientConn)
		case model.ProxySchemeSOCKS5:
			return s.socksTunnel(ctx, login, proxy, r, clientConn)
		}

		return nil
	}

REPEAT_LOOP:
	for range 3 {
		select {
		case <-ctx.Done():
			return ctx.Err()
		default:
			if tunnelErr = handleTunnel(); tunnelErr != nil {
				continue REPEAT_LOOP
			}

			break REPEAT_LOOP
		}
	}

	return tunnelErr
}

func (s *service) httpTunnel(ctx context.Context, login string, proxy model.Proxy, r *http.Request, clientConn net.Conn) error {
	proxyURL, err := proxy.URL()
	if err != nil {
		return err
	}

	var dealer net.Dialer
	destConn, err := dealer.DialContext(ctx, "tcp", proxyURL.Host)
	if err != nil {
		return err
	}
	defer destConn.Close()

	trafficConn := NewTrafficConn(destConn, s.ed, login, proxyURL.String(), string(proxy.Type))
	defer trafficConn.Close()

	authHeader := createProxyAuthHeader(proxy.Username, proxy.Password)
	connectReq := fmt.Sprintf("CONNECT %s HTTP/1.1\r\nHost: %s\r\nProxy-Authorization: %s\r\n\r\n",
		r.Host, r.Host, authHeader)

	_, err = trafficConn.Write([]byte(connectReq))
	if err != nil {
		return err
	}

	fullProxyResponse, err := readFullProxyResponse(trafficConn)
	if err != nil {
		return err
	}

	if !strings.Contains(fullProxyResponse, "200") {
		if strings.Contains(fullProxyResponse, "407") {
			slog.Warn(fmt.Sprintf("407 статус код: %s", proxyURL.String()), slog.Bool("go_notify", true))
			return errs.ErrInvalidProxyCredentials
		}

		return errors.New("unable to establish connection")
	}

	if _, err := clientConn.Write([]byte(fullProxyResponse)); err != nil {
		return err
	}

	wg := new(sync.WaitGroup)
	wg.Go(func() {
		if err := transfer(trafficConn, clientConn); err != nil {
			slog.Error("unable to transfer traffic from client to proxy", slog.String("err", err.Error()))
		}

	})
	wg.Go(func() {
		if err := transfer(clientConn, trafficConn); err != nil {
			slog.Error("unable to transfer traffic from proxy to client", slog.String("err", err.Error()))
		}
	})
	wg.Wait()

	return nil
}

func readFullProxyResponse(conn net.Conn) (string, error) {
	reader := bufio.NewReader(conn)

	statusLine, err := reader.ReadString('\n')
	if err != nil {
		return "", err
	}

	var response strings.Builder
	response.WriteString(statusLine)

	for {
		line, err := reader.ReadString('\n')
		if err != nil {
			return response.String(), err
		}
		response.WriteString(line)
		if line == "\r\n" || line == "\n" {
			break
		}
	}

	return response.String(), nil
}

func (s *service) socksTunnel(ctx context.Context, login string, proxyModel model.Proxy, r *http.Request, clientConn net.Conn) error {
	proxyURL, err := proxyModel.URL()
	if err != nil {
		return err
	}

	socksDialer, err := proxy.FromURL(proxyURL, proxy.Direct)
	if err != nil {
		return err
	}

	var destConn net.Conn
	if ctxDialer, ok := socksDialer.(proxy.ContextDialer); ok {
		destConn, err = ctxDialer.DialContext(ctx, "tcp", r.Host)
	} else {
		destConn, err = socksDialer.Dial("tcp", r.Host)
	}
	if err != nil {
		errMsg := err.Error()
		if strings.Contains(errMsg, "authentication failed") ||
			strings.Contains(errMsg, "no acceptable authentication methods") ||
			strings.Contains(errMsg, "SOCKS5 authentication required") ||
			strings.Contains(errMsg, "username/password") ||
			strings.Contains(errMsg, "407") {
			slog.Warn(fmt.Sprintf("407 статус код: %s", proxyURL.String()), slog.Bool("go_notify", true))
		}

		return err
	}
	defer destConn.Close()

	trafficConn := NewTrafficConn(destConn, s.ed, login, proxyURL.String(), string(proxyModel.Type))
	defer trafficConn.Close()

	if _, err := clientConn.Write([]byte("HTTP/1.1 200 Connection Established\r\n\r\n")); err != nil {
		return err
	}

	wg := new(sync.WaitGroup)
	wg.Go(func() {
		defer trafficConn.Close()
		if err := transfer(trafficConn, clientConn); err != nil {
			slog.Error("unable to transfer traffic from client to proxy", slog.String("err", err.Error()))
		}
	})
	wg.Go(func() {
		if err := transfer(clientConn, trafficConn); err != nil {
			slog.Error("unable to transfer traffic from proxy to client", slog.String("err", err.Error()))
		}
	})
	wg.Wait()

	return nil
}

func createProxyAuthHeader(log, pass string) string {
	auth := fmt.Sprintf("%s:%s", log, pass)
	encoded := base64.StdEncoding.EncodeToString([]byte(auth))
	return fmt.Sprintf("Basic %s", encoded)
}

func transfer(destination io.WriteCloser, source io.ReadCloser) error {
	if _, err := io.Copy(destination, source); err != nil && !errors.Is(err, net.ErrClosed) {
		return err
	}

	return nil
}
