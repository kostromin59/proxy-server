package proxy

import (
	"context"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net"
	"net/http"

	"proxy-server/internal/errs"
	"proxy-server/internal/handler/contextkeys"
	"proxy-server/internal/model"
)

type Service interface {
	Request(ctx context.Context, login string, filters model.ProxyParams, req *http.Request) (*http.Response, error)
	RequestTunnel(ctx context.Context, login string, filters model.ProxyParams, req *http.Request, clientConn net.Conn) error
}

type handler struct {
	service Service
}

func NewHandler(service Service) *handler {
	return &handler{
		service: service,
	}
}

func (h *handler) Proxy() http.HandlerFunc {
	const op = "proxy.handler.Proxy"
	return func(w http.ResponseWriter, r *http.Request) {
		log := slog.With(slog.String("op", op))

		login, ok := r.Context().Value(contextkeys.Login).(string)
		if !ok || login == "" {
			w.Header().Set("Proxy-Authenticate", "Basic realm=\"Proxy\"")
			http.Error(w, http.StatusText(http.StatusProxyAuthRequired), http.StatusProxyAuthRequired)
			return
		}

		log = log.
			With(slog.String("account", login)).
			With(slog.String("host", r.Host))

		headers := r.Header

		proxyType := headers.Get("X-Proxy-Type")
		if proxyType == "" {
			proxyType = string(model.ProxyTypeResident)
		}

		typ, err := model.NewProxyType(proxyType)
		if err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			log.Warn("invalid proxy type", slog.String("raw", proxyType), slog.String("err", err.Error()))
			return
		}

		proxySource := model.ProxySource("")
		headerProxySource := headers.Get("X-Proxy-Source")
		if headerProxySource != "" {
			src, err := model.NewProxySource(headerProxySource)
			if err != nil {
				http.Error(w, err.Error(), http.StatusBadRequest)
				log.Warn("invalid proxy source", slog.String("raw", headerProxySource), slog.String("err", err.Error()))
				return
			}
			proxySource = src
		}

		country := headers.Get("X-Proxy-Country")
		if country == "" {
			country = "ru"
		}

		params := model.ProxyParams{
			Type:     typ,
			Country:  country,
			Rotation: model.ProxyRotation(headers.Get("X-Proxy-Rotation")),
			Source:   proxySource,
		}

		if r.Method == http.MethodConnect {
			hijacker, ok := w.(http.Hijacker)
			if !ok {
				http.Error(w, "hijacking not supported", http.StatusInternalServerError)
				log.Warn("hijacking not supported")
				return
			}

			clientConn, _, err := hijacker.Hijack()
			if clientConn != nil {
				defer clientConn.Close()
			}
			if err != nil {
				http.Error(w, err.Error(), http.StatusServiceUnavailable)
				log.Error("unable to hijack", slog.String("err", err.Error()))
				return
			}

			if err := h.service.RequestTunnel(r.Context(), login, params, r, clientConn); err != nil {
				sendTunnelError(clientConn, err)
				log.Error("unable to request via tunnel", slog.String("err", err.Error()))
				return
			}

			return
		}

		proxyReq, err := http.NewRequest(http.MethodGet, r.URL.String(), r.Body)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			log.Error("unable to build request", slog.String("err", err.Error()))
			return
		}

		if proxyReq.URL.Scheme == "" {
			proxyReq.URL.Scheme = "https"
		}

		proxyReq.Header = headers
		proxyReq.Header.Del("Proxy-Authorization")
		proxyReq.Header.Del("Proxy-Connection")

		resp, err := h.service.Request(r.Context(), login, params, proxyReq)
		if err != nil {
			switch {
			case errors.Is(err, errs.ErrProxyNotFound):
				http.Error(w, err.Error(), http.StatusNotFound)
				log.Error("proxy not found")
			default:
				http.Error(w, err.Error(), http.StatusInternalServerError)
				log.Error("proxy error", slog.String("err", err.Error()))
			}
			return
		}
		defer resp.Body.Close()

		w.WriteHeader(resp.StatusCode)

		for k, values := range resp.Header {
			for _, v := range values {
				w.Header().Add(k, v)
			}
		}

		if _, err := io.Copy(w, resp.Body); err != nil {
			slog.Error("unable to copy response", slog.String("err", err.Error()))
			return
		}
	}
}

func sendTunnelError(conn net.Conn, err error) {
	var statusCode int
	var message string

	switch {
	case errors.Is(err, errs.ErrProxyNotFound):
		statusCode = http.StatusBadRequest
		message = "Proxy not found"
	case errors.Is(err, errs.ErrInvalidProxyCredentials):
		statusCode = http.StatusProxyAuthRequired
		message = "Proxy authentication failed"
	case errors.Is(err, context.Canceled):
		statusCode = http.StatusRequestTimeout
		message = "Request cancelled"
	default:
		statusCode = http.StatusBadGateway
		message = "Tunnel error: " + err.Error()
	}

	errorResponse := fmt.Sprintf("HTTP/1.1 %d %s\r\nContent-Length: %d\r\n\r\n%s",
		statusCode, http.StatusText(statusCode), len(message), message)

	if _, err := conn.Write([]byte(errorResponse)); err != nil {
		slog.Error("unable to write error response", slog.String("err", err.Error()))
	}
}
