package models

import (
	"time"

	"github.com/google/uuid"
)

type Metric struct {
	Time          time.Time `json:"time" db:"time"`
	ServerID      uuid.UUID `json:"server_id" db:"server_id"`
	CPUUsage      float64   `json:"cpu_usage" db:"cpu_usage"`
	MemoryUsed    int64     `json:"memory_used" db:"memory_used"`
	MemoryTotal   int64     `json:"memory_total" db:"memory_total"`
	DiskUsed      int64     `json:"disk_used" db:"disk_used"`
	DiskTotal     int64     `json:"disk_total" db:"disk_total"`
	NetRxBytes    int64     `json:"net_rx_bytes" db:"net_rx_bytes"`
	NetTxBytes    int64     `json:"net_tx_bytes" db:"net_tx_bytes"`
	Load1m        float64   `json:"load_1m" db:"load_1m"`
	Load5m        float64   `json:"load_5m" db:"load_5m"`
	Load15m       float64   `json:"load_15m" db:"load_15m"`
	UptimeSeconds int64     `json:"uptime_seconds" db:"uptime_seconds"`
}

func (m *Metric) MemoryUsagePercent() float64 {
	if m.MemoryTotal == 0 {
		return 0
	}
	return float64(m.MemoryUsed) / float64(m.MemoryTotal) * 100
}

func (m *Metric) DiskUsagePercent() float64 {
	if m.DiskTotal == 0 {
		return 0
	}
	return float64(m.DiskUsed) / float64(m.DiskTotal) * 100
}

type MetricIngestPayload struct {
	AgentToken string    `json:"agent_token"`
	Metric     Metric    `json:"metric"`
	Processes  []Process `json:"processes"`
	Services   []Service `json:"services"`
	AgentInfo  AgentInfo `json:"agent_info"`
}

type AgentInfo struct {
	Hostname  string `json:"hostname"`
	OS        string `json:"os"`
	Arch      string `json:"arch"`
	IPAddress string `json:"ip_address"`
}

type Process struct {
	Time          time.Time `json:"time" db:"time"`
	ServerID      uuid.UUID `json:"server_id" db:"server_id"`
	PID           int32     `json:"pid" db:"pid"`
	Name          string    `json:"name" db:"name"`
	CPUPercent    float64   `json:"cpu_percent" db:"cpu_percent"`
	MemoryPercent float64   `json:"memory_percent" db:"memory_percent"`
	Status        string    `json:"status" db:"status"`
}

type MetricQuery struct {
	ServerID   uuid.UUID
	From       time.Time
	To         time.Time
	Resolution string // 1m, 5m, 1h, 1d
}

type MetricsRange struct {
	ServerID uuid.UUID `json:"server_id"`
	From     time.Time `json:"from"`
	To       time.Time `json:"to"`
	Points   []Metric  `json:"points"`
}
