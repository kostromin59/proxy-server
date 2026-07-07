package registry

import (
	"context"
	"fmt"
	"log/slog"
	"net/http"
	"time"

	"proxy-server/internal/client/proxymarket"
	"proxy-server/internal/config"
	accounthandler "proxy-server/internal/handler/account"
	"proxy-server/internal/handler/passwordauth"
	proxyregistryhandler "proxy-server/internal/handler/proxyregistry"
	accountrepo "proxy-server/internal/repository/account"
	proxyregistryrepo "proxy-server/internal/repository/proxyregistry"
	accountservice "proxy-server/internal/service/account"
	proxyregistryservice "proxy-server/internal/service/proxyregistry"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/redis/go-redis/v9"
	"github.com/robfig/cron/v3"
)

func Run(cfg *config.Registry) error {
	redisClient := redis.NewClient(&redis.Options{
		Addr:     cfg.Redis.Conn,
		Password: cfg.Redis.Password,
		DB:       cfg.Redis.DB,
	})

	proxyMarketSource, err := proxymarket.NewResidentAdapter(cfg.ProxyMarketAPIKey, "")
	if err != nil {
		return err
	}
	proxyMarketServerSource, err := proxymarket.NewServerAdapter(cfg.ProxyMarketAPIKey, "")
	if err != nil {
		return err
	}

	proxyRegistryRepo := proxyregistryrepo.NewRepository(redisClient)
	proxyRegistryService := proxyregistryservice.NewService(proxyRegistryRepo, proxyMarketSource, proxyMarketServerSource)
	proxyRegistryHandler := proxyregistryhandler.NewHandler(proxyRegistryService)

	c := cron.New()
	updateProxyRegistry := func() {
		ctx, cancel := context.WithTimeout(context.Background(), 45*time.Minute)
		defer cancel()

		if err := proxyRegistryService.Update(ctx); err != nil {
			slog.Error("unable to update proxy registry", slog.String("err", err.Error()), slog.Bool("go_notify", true))
			return
		}

		slog.Info("proxies successefuly updated")
	}
	if _, err := c.AddFunc("0 * * * *", updateProxyRegistry); err != nil {
		return err
	}
	updateProxyRegistry()
	c.Start()

	pool, err := pgxpool.New(context.Background(), cfg.Postgres.DSN())
	if err != nil {
		return err
	}

	accountRepo := accountrepo.NewRepository(pool)
	accountService := accountservice.NewService(accountRepo)
	accountHandlers := accounthandler.NewHandler(accountService)

	passwordMiddleware := passwordauth.NewHandlePassword(cfg.Password)

	mux := http.NewServeMux()
	accountHandlers.Register(mux)
	proxyRegistryHandler.Register(mux)

	if err := http.ListenAndServe(fmt.Sprintf(":%d", cfg.RegistryPort), passwordMiddleware(mux)); err != nil {
		return err
	}

	return nil
}
