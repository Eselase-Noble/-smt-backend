package models

import (
	"time"

	"github.com/google/uuid"
)

type ServerStatus string

const (
	StatusOnline  ServerStatus = "online"
	StatusOffline ServerStatus = "offline"
	StatusWarning ServerStatus = "warning"
	StatusUnknown ServerStatus = "unknown"
)

type Server struct {
	ID          uuid.UUID    `json:"id" db:"id"`
	Name        string       `json:"name" db:"name"`
	Hostname    string       `json:"hostname" db:"hostname"`
	IPAddress   string       `json:"ip_address" db:"ip_address"`
	AgentToken  string       `json:"agent_token,omitempty" db:"agent_token"`
	Status      ServerStatus `json:"status" db:"status"`
	OS          string       `json:"os" db:"os"`
	Arch        string       `json:"arch" db:"arch"`
	Tags        []string     `json:"tags" db:"tags"`
	LastSeen    *time.Time   `json:"last_seen" db:"last_seen"`
	CreatedAt   time.Time    `json:"created_at" db:"created_at"`
	LatestMetric *Metric     `json:"latest_metric,omitempty" db:"-"`
}

type CreateServerInput struct {
	Name string   `json:"name" binding:"required"`
	Tags []string `json:"tags"`
}

type UpdateServerInput struct {
	Name string   `json:"name"`
	Tags []string `json:"tags"`
}
