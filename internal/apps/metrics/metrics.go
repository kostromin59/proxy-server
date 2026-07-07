package metrics

import (
	"context"
	"fmt"
	"log/slog"
	"net/http"
	"strings"
	"time"

	kafkaclient "proxy-server/internal/client/kafka"
	"proxy-server/internal/config"
	"proxy-server/internal/event"
	trafficmetric "proxy-server/internal/metrics/traffic"
	"proxy-server/internal/model"
	eventrepo "proxy-server/internal/repository/event"
	trafficservice "proxy-server/internal/service/traffic"
	"proxy-server/pkg/kafka"

	"github.com/IBM/sarama"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/prometheus/client_golang/prometheus"
	"github.com/robfig/cron/v3"
)

func Run(cfg *config.Metrics) error {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	pool, err := pgxpool.New(ctx, cfg.Postgres.DSN())
	if err != nil {
		return err
	}

	consumer, err := kafka.NewConsumer(cfg.KafkaHosts)
	if err != nil {
		return err
	}

	promRegistry := prometheus.NewRegistry()

	trafficMetric, err := trafficmetric.New(promRegistry)
	if err != nil {
		return err
	}

	eventRepo := eventrepo.NewRepository(pool)

	trafficService := trafficservice.NewService(trafficMetric, eventRepo)

	trafficEventCh, err := kafkaclient.NewListener[event.Traffic](ctx, consumer, cfg.TrafficKafkaTopic, sarama.OffsetOldest)
	if err != nil {
		return err
	}

	trafficService.Listen(ctx, trafficEventCh)

	c := cron.New()
	notifyTraffic := func() {
		ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
		defer cancel()

		now := time.Now()
		from := time.Date(now.Year(), now.Month(), 1, 0, 0, 0, 0, now.Location()).AddDate(0, -1, 0)
		to := time.Date(now.Year(), now.Month(), 1, 0, 0, 0, 0, now.Location()).AddDate(0, 0, -1)

		m, err := eventRepo.TrafficByAccounts(ctx, model.ProxyTypeResident, from, to)
		if err != nil {
			slog.Error("unable to load location for monthly traffic notification", slog.String("err", err.Error()), slog.Bool("go_notify", true))
			return
		}

		if len(m) == 0 {
			slog.Warn(fmt.Sprintf("Трафик с %s по %s не был найден", from.Format(time.DateOnly), to.Format(time.DateOnly)), slog.Bool("go_notify", true))
			return
		}

		var msg strings.Builder
		fmt.Fprintf(&msg, "Количество использованного трафика резидентских прокси с %s по %s:", from.Format(time.DateOnly), to.Format(time.DateOnly))
		for acc, traffic := range m {
			fmt.Fprintf(&msg, "\n%s: %.2f GB", acc, traffic)
		}

		slog.Info(msg.String(), slog.Bool("go_notify", true))
	}
	notifyTraffic()
	if _, err := c.AddFunc("0 9 1 * *", notifyTraffic); err != nil {
		return err
	}
	c.Start()

	mux := http.NewServeMux()
	mux.Handle("/metrics/traffic", trafficMetric.Handler())

	if err := http.ListenAndServe(fmt.Sprintf(":%d", cfg.MetricsPort), mux); err != nil {
		return err
	}

	return nil
}
