package main

import (
	"fmt"
	"net/http"

	"github.com/timosha256/exchange-info-collector/internal/handlers"
	"github.com/timosha256/exchange-info-collector/internal/redis"
	"github.com/timosha256/exchange-info-collector/pkg/logger"
)

func main() {
	env := "development"
	appLogger := logger.New(env)

	redisCfg := redis.DefaultConfig()
	redisClient, err := redis.NewClient(redisCfg)
	if err != nil {
		appLogger.Error("", err)
		return
	}

	wsHandler := handlers.NewWebSocketHandler(appLogger, redisClient)

	http.HandleFunc("/ws", wsHandler.HandleWS)

	port := 8080
	appLogger.Info("Server starting on port:", port)
	err = http.ListenAndServe(fmt.Sprintf(":%d", port), nil)
	if err != nil {
		appLogger.Error("Could not start HTTP server")
	}

}
