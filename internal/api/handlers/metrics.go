package handlers

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/vigil/backend/internal/models"
	"github.com/vigil/backend/internal/services"
)

type MetricHandler struct {
	svc *services.MetricService
}

func NewMetricHandler(svc *services.MetricService) *MetricHandler {
	return &MetricHandler{svc: svc}
}

func (h *MetricHandler) Ingest(c *gin.Context) {
	var payload models.MetricIngestPayload
	if err := c.ShouldBindJSON(&payload); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if err := h.svc.Ingest(c.Request.Context(), payload); err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusAccepted, gin.H{"ok": true})
}
