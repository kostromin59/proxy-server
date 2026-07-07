package proxyauth

import (
	"context"
	"encoding/base64"
	"errors"
	"log/slog"
	"net/http"

	"strings"

	"proxy-server/internal/errs"
	"proxy-server/internal/handler/contextkeys"
	"proxy-server/internal/model"
)

type AccountService interface {
	Login(ctx context.Context, login, password string) (model.Account, error)
}

type middleware struct {
	accountService AccountService
}

func NewMiddleware(accountService AccountService) *middleware {
	return &middleware{
		accountService: accountService,
	}
}

func (m *middleware) HandleAuth(next http.Handler) http.HandlerFunc {
	const op = "proxyauth.middleware.HandleAuth"
	log := slog.With(slog.String("op", op))

	return func(w http.ResponseWriter, r *http.Request) {
		auth := r.Header.Get("Proxy-Authorization")
		login, password, ok := parseBasicAuth(auth)
		if !ok {
			w.Header().Set("Proxy-Authenticate", "Basic realm=\"Proxy\"")
			http.Error(w, http.StatusText(http.StatusProxyAuthRequired), http.StatusProxyAuthRequired)
			return
		}

		log := log.With(slog.String("login", login))

		if _, err := m.accountService.Login(r.Context(), login, password); err != nil {
			switch {
			case errors.Is(err, errs.ErrAccountUnauthorized), errors.Is(err, errs.ErrAccountNotFound):
				http.Error(w, http.StatusText(http.StatusUnauthorized), http.StatusUnauthorized)
			default:
				http.Error(w, http.StatusText(http.StatusInternalServerError), http.StatusInternalServerError)
				log.Error("unable to login", slog.String("err", err.Error()))
			}
			return
		}

		ctx := context.WithValue(r.Context(), contextkeys.Login, login)
		r = r.WithContext(ctx)

		next.ServeHTTP(w, r)
	}
}

func parseBasicAuth(auth string) (username, password string, ok bool) {
	const prefix = "Basic "
	if !strings.HasPrefix(auth, prefix) {
		return "", "", false
	}

	decoded, err := base64.StdEncoding.DecodeString(auth[len(prefix):])
	if err != nil {
		return "", "", false
	}

	credentials := string(decoded)
	colon := strings.Index(credentials, ":")
	if colon < 0 {
		return "", "", false
	}

	return credentials[:colon], credentials[colon+1:], true
}
