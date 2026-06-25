package websocket

import "github.com/vigil/backend/internal/models"

type MessageType string

const (
	MsgMetricUpdate  MessageType = "metric_update"
	MsgServerStatus  MessageType = "server_status"
	MsgAlert         MessageType = "alert"
	MsgPing          MessageType = "ping"
	MsgPong          MessageType = "pong"
)

type Message struct {
	Type     MessageType `json:"type"`
	ServerID string      `json:"server_id,omitempty"`
	Payload  interface{} `json:"payload"`
}

type MetricUpdatePayload struct {
	Server    *models.Server   `json:"server"`
	Metric    *models.Metric   `json:"metric"`
	Processes []models.Process `json:"processes"`
	Services  []models.Service `json:"services"`
}

type ServerStatusPayload struct {
	ServerID string             `json:"server_id"`
	Status   models.ServerStatus `json:"status"`
}
