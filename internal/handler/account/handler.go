package account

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
	FindAll(ctx context.Context) ([]model.Account, error)
	Create(ctx context.Context, login, password string) (model.Account, error)
	Delete(ctx context.Context, login string) error
	RefreshPassword(ctx context.Context, login string, password string) error
}

type handler struct {
	service Service
}

func NewHandler(service Service) *handler {
	return &handler{
		service: service,
	}
}

func (h *handler) Register(mux *http.ServeMux) {
	group := http.NewServeMux()
	group.Handle("GET /", h.FindAll())
	group.Handle("POST /", h.Create())
	group.Handle("POST /{login}/refresh", h.RefreshPassword())
	group.Handle("DELETE /{login}", h.Delete())

	mux.Handle("/accounts", group)
}

func (h *handler) FindAll() http.HandlerFunc {
	const op = "account.handler.FindAll"
	return func(w http.ResponseWriter, r *http.Request) {
		log := slog.With(slog.String("op", op))

		accounts, err := h.service.FindAll(r.Context())
		if err != nil {
			switch {
			case errors.Is(err, errs.ErrAccountNotFound):
				http.Error(w, http.StatusText(http.StatusNotFound), http.StatusNotFound)
			default:
				http.Error(w, http.StatusText(http.StatusInternalServerError), http.StatusInternalServerError)
				log.Error("unable to find all accounts", slog.String("err", err.Error()))
			}
			return
		}

		if err := json.NewEncoder(w).Encode(AccountsToDTOs(accounts)); err != nil {
			log.Error("unable to encode response", slog.String("err", err.Error()))
			return
		}
	}
}

func (h *handler) Create() http.HandlerFunc {
	const op = "account.handler.Create"
	return func(w http.ResponseWriter, r *http.Request) {
		log := slog.With(slog.String("op", op))

		var dto CreateDTO
		if err := json.NewDecoder(r.Body).Decode(&dto); err != nil {
			http.Error(w, http.StatusText(http.StatusBadRequest), http.StatusBadRequest)
			log.Error("unable to decode body", slog.String("err", err.Error()))
			return
		}
		defer r.Body.Close()

		account, err := h.service.Create(r.Context(), dto.Login, dto.Password)
		if err != nil {
			switch {
			case errors.Is(err, errs.ErrAccountAlreadyExists):
				http.Error(w, "Account already exists", http.StatusConflict)
			default:
				http.Error(w, http.StatusText(http.StatusInternalServerError), http.StatusInternalServerError)
				log.Error("unable to create account", slog.String("err", err.Error()))
			}
			return
		}

		w.WriteHeader(http.StatusCreated)
		if err := json.NewEncoder(w).Encode(AccountToDTO(account)); err != nil {
			log.Error("unable to encode response", slog.String("err", err.Error()))
			return
		}
	}
}

func (h *handler) Delete() http.HandlerFunc {
	const op = "account.handler.Delete"
	return func(w http.ResponseWriter, r *http.Request) {
		log := slog.With(slog.String("op", op))

		login := r.PathValue("login")
		if err := h.service.Delete(r.Context(), login); err != nil {
			switch {
			case errors.Is(err, errs.ErrAccountNotFound):
				http.Error(w, http.StatusText(http.StatusNotFound), http.StatusNotFound)
			default:
				http.Error(w, http.StatusText(http.StatusInternalServerError), http.StatusInternalServerError)
				log.Error("unable to delete account", slog.String("err", err.Error()))
			}
			return
		}

		w.WriteHeader(http.StatusNoContent)
	}
}

func (h *handler) RefreshPassword() http.HandlerFunc {
	const op = "account.handler.RefreshPassword"
	return func(w http.ResponseWriter, r *http.Request) {
		log := slog.With(slog.String("op", op))

		login := r.PathValue("login")

		var dto RefreshPasswordDTO
		if err := json.NewDecoder(r.Body).Decode(&dto); err != nil {
			http.Error(w, http.StatusText(http.StatusBadRequest), http.StatusBadRequest)
			log.Error("unable to decode body", slog.String("err", err.Error()))
			return
		}
		defer r.Body.Close()

		if err := h.service.RefreshPassword(r.Context(), login, dto.Password); err != nil {
			switch {
			case errors.Is(err, errs.ErrAccountNotFound):
				http.Error(w, http.StatusText(http.StatusNotFound), http.StatusNotFound)
			default:
				http.Error(w, http.StatusText(http.StatusInternalServerError), http.StatusInternalServerError)
				log.Error("unable to refresh password", slog.String("err", err.Error()))
			}
			return
		}
	}
}
