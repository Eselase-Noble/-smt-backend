package models

import (
	"time"

	"github.com/google/uuid"
)

type AlertSeverity string

const (
	SeverityInfo     AlertSeverity = "info"
	SeverityWarning  AlertSeverity = "warning"
	SeverityCritical AlertSeverity = "critical"
)

type AlertRule struct {
	ID              uuid.UUID     `json:"id" db:"id"`
	ServerID        *uuid.UUID    `json:"server_id" db:"server_id"`
	Metric          string        `json:"metric" db:"metric"`
	Operator        string        `json:"operator" db:"operator"`
	Threshold       float64       `json:"threshold" db:"threshold"`
	DurationSeconds int           `json:"duration_seconds" db:"duration_seconds"`
	Severity        AlertSeverity `json:"severity" db:"severity"`
	IsActive        bool          `json:"is_active" db:"is_active"`
	CreatedBy       uuid.UUID     `json:"created_by" db:"created_by"`
	CreatedAt       time.Time     `json:"created_at" db:"created_at"`
}

type CreateAlertRuleInput struct {
	ServerID        *uuid.UUID    `json:"server_id"`
	Metric          string        `json:"metric" binding:"required"`
	Operator        string        `json:"operator" binding:"required,oneof=> < >= <="`
	Threshold       float64       `json:"threshold" binding:"required"`
	DurationSeconds int           `json:"duration_seconds"`
	Severity        AlertSeverity `json:"severity"`
}

type Alert struct {
	ID          uuid.UUID     `json:"id" db:"id"`
	RuleID      *uuid.UUID    `json:"rule_id" db:"rule_id"`
	ServerID    uuid.UUID     `json:"server_id" db:"server_id"`
	Severity    AlertSeverity `json:"severity" db:"severity"`
	Message     string        `json:"message" db:"message"`
	IsResolved  bool          `json:"is_resolved" db:"is_resolved"`
	TriggeredAt time.Time     `json:"triggered_at" db:"triggered_at"`
	ResolvedAt  *time.Time    `json:"resolved_at" db:"resolved_at"`
}
