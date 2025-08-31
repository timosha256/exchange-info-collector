package main

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/robfig/cron/v3"
	"github.com/timosha256/exchange-info-collector/internal/parser"
	"github.com/timosha256/exchange-info-collector/internal/redis"
	"github.com/timosha256/exchange-info-collector/pkg/logger"
)

func main() {
	env := "development"
	ctx := context.Background()
	appLogger := logger.New(env)

	// REDIS
	redisCfg := redis.DefaultConfig()
	redisClient, err := redis.NewClient(redisCfg)
	if err != nil {
		appLogger.Error("", err)
		return
	}

	// CRON
	c := cron.New(cron.WithSeconds())
	c.AddFunc("0 0 * * * *", func() {
		announcementParser := parser.NewAnnouncementParser(appLogger)
		binanceListings, err := announcementParser.ParseBinance(1, 50)
		if err != nil {
			appLogger.Info("Could not parse Binance announcements")
			return
		}

		for i := range binanceListings {
			strJSON, err := json.Marshal(binanceListings[i])
			if err != nil {
				appLogger.Error("Binance listing marshal error:", err)
				continue
			}
			redisClient.Set(
				ctx,
				fmt.Sprintf("binance_listing:%s", binanceListings[i].ID),
				string(strJSON),
				7*24*time.Hour,
			)
		}
	})

	c.Start()
	defer c.Stop()

	select {}
}
