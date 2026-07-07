package main

import (
	"log/slog"
	"os"

	"proxy-server/internal/apps/registry"
	"proxy-server/internal/config"

	"github.com/joho/godotenv"
	"github.com/kelseyhightower/envconfig"
	loki "github.com/magnetde/slog-loki"
)

var (
	lokiHandler *loki.Handler
	debug       = true
)

func init() {
	// Необходимо создать файл .env и указать DEBUG=true для разработки и DEBUG=false для прода
	if err := godotenv.Load(".env"); err != nil {
		slog.Warn(".env not found", slog.String("err", err.Error()))
	}

	debug = os.Getenv("DEBUG") == "true"

	// Loki handler
	lokiHandler = loki.NewHandler(
		os.Getenv("LOKI_URL"),
		loki.WithName("Proxy Server (Registry)"),
		loki.WithBatchSize(1),
		loki.WithLabelsEnabled(loki.LabelAttrs, loki.LabelLevel, loki.LabelMessage),
	)

	// Level for slog text handler
	lvl := slog.LevelDebug
	if !debug {
		lvl = slog.LevelInfo
	}

	// Setup logger (since go 1.26)
	logger := slog.New(slog.NewMultiHandler(
		lokiHandler,
		slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{
			Level: lvl,
		}),
	)).
		With(slog.String("task", os.Getenv("TASK"))).
		With(slog.String("task_image", os.Getenv("TASK_IMAGE_URL"))).
		With(slog.String("server", os.Getenv("SERVER"))).
		With(slog.String("ping", "@kostromin59"))

	slog.SetDefault(logger)
}

func main() {
	defer lokiHandler.Close()
	defer func() {
		if err := recover(); err != nil {
			slog.Error("panic", slog.Any("err", err), slogNotify())
		}
	}()

	var cfg config.Registry
	if err := envconfig.Process("", &cfg); err != nil {
		panic(err)
	}

	if err := registry.Run(&cfg); err != nil {
		panic(err)
	}
}

func slogNotify() slog.Attr {
	key := "go_notify"
	if debug {
		key = "go_silent_notify"
	}
	return slog.Bool(key, true)
}
