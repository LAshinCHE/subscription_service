package main

import (
	"net/http"
	"subscription_service/intrernal/config"
	"subscription_service/intrernal/logger"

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
		Addr: conf.HTTP.Port,
	}

	log.Info("http server listening",
		zap.String("addr", conf.HTTP.Port),
	)

	if err = server.ListenAndServe(); err != nil {
		log.Fatal("http server stopped", zap.Error(err))

	}
}
