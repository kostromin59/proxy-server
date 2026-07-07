package proxyserver

import (
	"context"
	"fmt"
	"net/http"

	kafkaclient "proxy-server/internal/client/kafka"
	"proxy-server/internal/config"
	proxyhandler "proxy-server/internal/handler/proxy"
	"proxy-server/internal/handler/proxyauth"
	accountrepo "proxy-server/internal/repository/account"
	proxyregistryrepo "proxy-server/internal/repository/proxyregistry"
	accountservice "proxy-server/internal/service/account"
	proxyservice "proxy-server/internal/service/proxy"
	proxyregistryservice "proxy-server/internal/service/proxyregistry"
	"proxy-server/pkg/kafka"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/redis/go-redis/v9"
)

func Run(cfg *config.ProxyServer) error {
	// ctx, cancel := context.WithCancel(context.Background())
	// defer cancel()

	redisClient := redis.NewClient(&redis.Options{
		Addr:     cfg.Redis.Conn,
		Password: cfg.Redis.Password,
		DB:       cfg.Redis.DB,
	})

	pool, err := pgxpool.New(context.TODO(), cfg.Postgres.DSN())
	if err != nil {
		return err
	}

	asyncProducer, err := kafka.NewAsyncProducer(cfg.KafkaHosts)
	if err != nil {
		return err
	}

	asyncDispatcher := kafkaclient.NewAsyncDispatcher(asyncProducer, cfg.TrafficKafkaTopic)

	proxyRegistryRepo := proxyregistryrepo.NewRepository(redisClient)
	proxyRegistryService := proxyregistryservice.NewService(proxyRegistryRepo)

	accountRepo := accountrepo.NewRepository(pool)
	accountService := accountservice.NewService(accountRepo)

	proxyAuthMiddleware := proxyauth.NewMiddleware(accountService)
	proxyService := proxyservice.NewService(asyncDispatcher, proxyRegistryService)
	proxyHandler := proxyhandler.NewHandler(proxyService)

	if err := http.ListenAndServe(fmt.Sprintf(":%d", cfg.Port), proxyAuthMiddleware.HandleAuth(proxyHandler.Proxy())); err != nil {
		return err
	}

	return nil
}
