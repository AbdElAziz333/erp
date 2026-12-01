package app

import (
	"context"
	"erp/pkg/config"
	"os"
	"os/signal"
	"syscall"

	"github.com/sirupsen/logrus"
)

func Main[C any](name string, run func(ctx context.Context, cfg *C) error) {
	logrus.SetFormatter(&logrus.JSONFormatter{})
	logrus.SetOutput(os.Stdout)
	logrus.SetLevel(logrus.InfoLevel)

	cfg, err := config.Load[C](name)
	if err != nil {
		logrus.WithError(err).Fatalf("%s: load config", name)
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	err = run(ctx, cfg)
	stop()

	if err != nil {
		logrus.WithError(err).Fatalf("%s stopped", name)
	}
	
	logrus.Infof("%s stopped gracefully", name)
}