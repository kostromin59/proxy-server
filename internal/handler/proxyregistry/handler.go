package proxyregistry

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"

	"proxy-server/internal/errs"
	"proxy-server/internal/model"
)

type Service interface {
	FindAll(ctx context.Context, filters model.ProxyParams) ([]model.Proxy, error)
}

type handler struct {
	service Service
}

func NewHandler(service Service) *handler {
	return &handler{
		service: service,
	}
}

func (h *handler) FindAll() http.HandlerFunc {
	const op = "proxyregistry.handler.FindAll"
	return func(w http.ResponseWriter, r *http.Request) {
		log := slog.With(slog.String("op", op))

		q := r.URL.Query()
		rawType := q.Get("type")
		country := q.Get("country")
		rawRotation := q.Get("rotation")
		rawSource := q.Get("source")

		var typ model.ProxyType
		if rawType != "" {
			t, err := model.NewProxyType(rawType)
			if err != nil {
				http.Error(w, "Invalid proxy type param", http.StatusBadRequest)
				return
			}
			typ = t
		}

		var source model.ProxySource
		if rawSource != "" {
			s, err := model.NewProxySource(rawSource)
			if err != nil {
				http.Error(w, "Invalid proxy source param", http.StatusBadRequest)
				return
			}
			source = s
		}

		filters := model.ProxyParams{
			Country:  country,
			Rotation: model.ProxyRotation(rawRotation),
			Type:     typ,
			Source:   source,
		}

		proxies, err := h.service.FindAll(r.Context(), filters)
		if err != nil {
			switch {
			case errors.Is(err, errs.ErrProxyNotFound):
				http.Error(w, http.StatusText(http.StatusNotFound), http.StatusNotFound)
			default:
				http.Error(w, http.StatusText(http.StatusInternalServerError), http.StatusInternalServerError)
				log.Error("unable to find all proxies", slog.String("err", err.Error()))
			}
			return
		}

		dtos, err := ProxiesToDTO(proxies)
		if err != nil {
			http.Error(w, http.StatusText(http.StatusInternalServerError), http.StatusInternalServerError)
			log.Error("unable to convert proxies", slog.String("err", err.Error()))
			return
		}

		if err := json.NewEncoder(w).Encode(dtos); err != nil {
			log.Error("unable to encode proxies", slog.String("err", err.Error()))
			return
		}
	}
}

func (h *handler) Register(mux *http.ServeMux) {
	group := http.NewServeMux()
	group.Handle("GET /", h.FindAll())

	mux.Handle("/proxies", group)
}
