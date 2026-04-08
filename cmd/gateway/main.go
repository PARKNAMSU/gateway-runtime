package main

import (
	"context"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/PARKNAMSU/gateway-runtime/internal/app"
	"github.com/PARKNAMSU/gateway-runtime/internal/config"
	"github.com/PARKNAMSU/gateway-runtime/pkg/xlog"
	"go.uber.org/zap"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		panic(err)
	}

	log, err := xlog.New(cfg.Env)
	if err != nil {
		panic(err)
	}
	defer func() { _ = log.Sync() }()

	a, err := app.New(cfg, log)
	if err != nil {
		log.Fatal("app init failed", zap.Error(err))
	}

	// start server
	go func() {
		log.Info("server starting", zap.String("addr", cfg.HTTPAddr))
		if err := a.Server.Start(); err != nil {
			log.Fatal("server stopped", zap.Error(err))
		}
	}()

	// wait signal
	stop := make(chan os.Signal, 1)
	signal.Notify(stop, syscall.SIGINT, syscall.SIGTERM)
	<-stop

	log.Info("shutting down...")
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if err := a.Server.Shutdown(ctx); err != nil {
		log.Error("shutdown error", zap.Error(err))
	}
	log.Info("bye")
}