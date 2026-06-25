package models

import (
	"time"

	"github.com/google/uuid"
)

type Service struct {
	ServerID    uuid.UUID `json:"server_id" db:"server_id"`
	Name        string    `json:"name"         db:"name"`
	LoadState   string    `json:"load_state"   db:"load_state"`
	ActiveState string    `json:"active_state" db:"active_state"`
	SubState    string    `json:"sub_state"    db:"sub_state"`
	Description string    `json:"description"  db:"description"`
	PID         int32     `json:"pid"          db:"pid"`
	CPUPercent  float64   `json:"cpu_percent"  db:"cpu_percent"`
	MemoryBytes int64     `json:"memory_bytes" db:"memory_bytes"`
	UpdatedAt   time.Time `json:"updated_at"   db:"updated_at"`
}
