package models

type WSMessage struct {
	Type int         `json:"type"`
	Data interface{} `json:"data"`
}
