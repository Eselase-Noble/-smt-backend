package handlers

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/vigil/backend/internal/models"
)

type AlertHandler struct {
	db *pgxpool.Pool
}

func NewAlertHandler(db *pgxpool.Pool) *AlertHandler {
	return &AlertHandler{db: db}
}

func (h *AlertHandler) ListAlerts(c *gin.Context) {
	rows, err := h.db.Query(c.Request.Context(), `
		SELECT id, rule_id, server_id, severity, message, is_resolved, triggered_at, resolved_at
		FROM alerts ORDER BY triggered_at DESC LIMIT 100
	`)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	defer rows.Close()

	var alerts []models.Alert
	for rows.Next() {
		a := models.Alert{}
		if err := rows.Scan(&a.ID, &a.RuleID, &a.ServerID, &a.Severity, &a.Message, &a.IsResolved, &a.TriggeredAt, &a.ResolvedAt); err != nil {
			continue
		}
		alerts = append(alerts, a)
	}
	if alerts == nil {
		alerts = []models.Alert{}
	}
	c.JSON(http.StatusOK, gin.H{"data": alerts})
}

func (h *AlertHandler) ResolveAlert(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid alert id"})
		return
	}

	_, err = h.db.Exec(c.Request.Context(),
		`UPDATE alerts SET is_resolved = true, resolved_at = NOW() WHERE id = $1`, id,
	)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"ok": true})
}

func (h *AlertHandler) CreateRule(c *gin.Context) {
	var input models.CreateAlertRuleInput
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if input.Severity == "" {
		input.Severity = models.SeverityWarning
	}
	if input.DurationSeconds == 0 {
		input.DurationSeconds = 60
	}

	id := uuid.New()
	_, err := h.db.Exec(c.Request.Context(), `
		INSERT INTO alert_rules (id, server_id, metric, operator, threshold, duration_seconds, severity, is_active, created_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, true, NOW())
	`, id, input.ServerID, input.Metric, input.Operator, input.Threshold, input.DurationSeconds, input.Severity)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, gin.H{"id": id})
}
