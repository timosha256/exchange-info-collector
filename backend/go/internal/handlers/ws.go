package handlers

import (
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	"github.com/gorilla/websocket"
	"github.com/timosha256/exchange-info-collector/internal/models"
	"github.com/timosha256/exchange-info-collector/internal/redis"
	"github.com/timosha256/exchange-info-collector/pkg/logger"
)

type WebSocketHandler struct {
	upgrader    websocket.Upgrader
	logger      *logger.Logger
	redisClient *redis.Client
}

func NewWebSocketHandler(logger *logger.Logger, redisClient *redis.Client) *WebSocketHandler {
	upgrader := websocket.Upgrader{
		ReadBufferSize:  1024,
		WriteBufferSize: 1024,
		CheckOrigin: func(r *http.Request) bool {
			return true
		},
	}

	return &WebSocketHandler{
		upgrader:    upgrader,
		logger:      logger,
		redisClient: redisClient,
	}
}

func (h *WebSocketHandler) HandleWS(w http.ResponseWriter, r *http.Request) {
	conn, err := h.upgrader.Upgrade(w, r, nil)
	if err != nil {
		h.logger.Error("Upgrade error:", err)
		return
	}
	defer conn.Close()

	dataKey := r.URL.Query().Get("dataKey")
	exchange := r.URL.Query().Get("exchange")
	interval := r.URL.Query().Get("interval")

	tickerInterval, err := time.ParseDuration(interval)
	if err != nil {
		h.logger.Error("Could not parse interval:", err)
		conn.WriteMessage(websocket.TextMessage, []byte("Incorrect interval"))
	}

	ticker := time.NewTicker(tickerInterval)
	defer ticker.Stop()

	go func() {
		for {
			if _, _, err := conn.ReadMessage(); err != nil {
				h.logger.Info("WebSocket closed:", err)
				conn.Close()
				return
			}
		}
	}()

	for {
		select {
		case <-ticker.C:
			data, err := h.redisClient.GetAll(r.Context(), fmt.Sprintf("%s_%s:*", exchange, dataKey))
			h.logger.Info("Redis data:", data)
			if err != nil {
				wErr := conn.WriteMessage(
					websocket.TextMessage,
					[]byte(fmt.Sprintf("Could not get data for dataKey=%s, exchange=%s", dataKey, exchange)),
				)
				if wErr != nil {
					h.logger.Error("WebSocket write error:", wErr)
					return
				}

				continue
			}

			if err := conn.WriteJSON(data); err != nil {
				h.logger.Error("WebSocket write JSON error:", err)
				return
			}
		}
	}
}

func (h *WebSocketHandler) sendJSONMessage(conn *websocket.Conn, msgType int, data interface{}) error {
	message := models.WSMessage{
		Type: msgType,
		Data: data,
	}

	bytes, err := json.Marshal(message)
	if err != nil {
		h.logger.Error("Could not send message:", err)
	}

	return conn.WriteMessage(msgType, bytes)
}
