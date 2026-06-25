package handlers

import (
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/vigil/backend/internal/models"
	"github.com/vigil/backend/internal/services"
)

type ServerHandler struct {
	svc *services.ServerService
}

func NewServerHandler(svc *services.ServerService) *ServerHandler {
	return &ServerHandler{svc: svc}
}

func (h *ServerHandler) List(c *gin.Context) {
	servers, err := h.svc.GetAll(c.Request.Context())
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	if servers == nil {
		servers = []*models.Server{}
	}
	c.JSON(http.StatusOK, gin.H{"data": servers, "total": len(servers)})
}

func (h *ServerHandler) Create(c *gin.Context) {
	var input models.CreateServerInput
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	server, err := h.svc.Create(c.Request.Context(), input)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, gin.H{"data": server})
}

func (h *ServerHandler) Get(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid server id"})
		return
	}

	server, err := h.svc.GetByID(c.Request.Context(), id)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "server not found"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"data": server})
}

func (h *ServerHandler) Delete(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid server id"})
		return
	}

	if err := h.svc.Delete(c.Request.Context(), id); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusNoContent, nil)
}

func (h *ServerHandler) GetMetrics(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid server id"})
		return
	}

	from, _ := time.Parse(time.RFC3339, c.DefaultQuery("from", time.Now().Add(-1*time.Hour).Format(time.RFC3339)))
	to, _ := time.Parse(time.RFC3339, c.DefaultQuery("to", time.Now().Format(time.RFC3339)))
	resolution := c.DefaultQuery("resolution", "1m")

	metrics, err := h.svc.GetMetricsRange(c.Request.Context(), models.MetricQuery{
		ServerID:   id,
		From:       from,
		To:         to,
		Resolution: resolution,
	})
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	if metrics == nil {
		metrics = []models.Metric{}
	}

	c.JSON(http.StatusOK, gin.H{"data": metrics, "from": from, "to": to, "resolution": resolution})
}

func (h *ServerHandler) GetProcesses(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid server id"})
		return
	}

	procs, err := h.svc.GetProcesses(c.Request.Context(), id)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	if procs == nil {
		procs = []models.Process{}
	}

	c.JSON(http.StatusOK, gin.H{"data": procs})
}

func (h *ServerHandler) GetServices(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid server id"})
		return
	}

	svcs, err := h.svc.GetServices(c.Request.Context(), id)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	if svcs == nil {
		svcs = []models.Service{}
	}

	c.JSON(http.StatusOK, gin.H{"data": svcs, "total": len(svcs)})
}
