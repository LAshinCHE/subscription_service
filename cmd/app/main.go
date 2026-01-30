package main

import (
	"context"
	"net/http"
	"os"
	"os/signal"
	"subscription_service/internal/config"
	"subscription_service/internal/logger"
	"syscall"
	"time"

	"go.uber.org/zap"
)

var configPath = "../../.env/config.yaml"

func main() {

	conf, err := config.LoadConfig(configPath)
	if err != nil {
		panic(err)
	}

	log, err := logger.New(conf.Log, conf.ENV)
	if err != nil {
		panic(err)
	}
	defer log.Sync()

	log.Info("config loaded successfully")

	server := http.Server{
		Addr:         conf.HTTP.Port,
		ReadTimeout:  5 * time.Second,
		WriteTimeout: 10 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	errCh := make(chan error, 1)
	go func() {
		log.Info("http server listening",
			zap.String("addr", conf.HTTP.Port),
		)
		if err = server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			errCh <- err

		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)

	select {
	case err := <-errCh:
		log.Error("http server error", zap.Error(err))

	case sig := <-quit:
		log.Info("shutdown signal received", zap.String("signal", sig.String()))
	}

	log.Info("shutting down server...")
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if err := server.Shutdown(ctx); err != nil {
		log.Error("server shutdown failed", zap.Error(err))
	} else {
		log.Info("server shutdown completed gracefully")
	}

}
