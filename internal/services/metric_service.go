package services

import (
	"context"
	"fmt"
	"time"

	"github.com/vigil/backend/internal/models"
	"github.com/vigil/backend/internal/repository"
	ws "github.com/vigil/backend/internal/websocket"
)

type MetricService struct {
	serverRepo  *repository.ServerRepository
	metricRepo  *repository.MetricRepository
	serviceRepo *repository.ServiceRepository
	hub         *ws.Hub
}

func NewMetricService(
	sr *repository.ServerRepository,
	mr *repository.MetricRepository,
	svr *repository.ServiceRepository,
	hub *ws.Hub,
) *MetricService {
	return &MetricService{serverRepo: sr, metricRepo: mr, serviceRepo: svr, hub: hub}
}

func (s *MetricService) Ingest(ctx context.Context, payload models.MetricIngestPayload) error {
	server, err := s.serverRepo.GetByAgentToken(ctx, payload.AgentToken)
	if err != nil {
		return fmt.Errorf("invalid agent token")
	}

	now := time.Now()
	payload.Metric.Time = now
	payload.Metric.ServerID = server.ID

	if err := s.metricRepo.Insert(ctx, &payload.Metric); err != nil {
		return fmt.Errorf("insert metric: %w", err)
	}

	if len(payload.Processes) > 0 {
		for i := range payload.Processes {
			payload.Processes[i].Time = now
			payload.Processes[i].ServerID = server.ID
		}
		_ = s.metricRepo.InsertProcesses(ctx, payload.Processes)
	}

	if len(payload.Services) > 0 {
		for i := range payload.Services {
			payload.Services[i].ServerID = server.ID
		}
		_ = s.serviceRepo.Upsert(ctx, payload.Services)
	}

	if err := s.serverRepo.UpdateAgentInfo(ctx, server.ID, payload.AgentInfo); err != nil {
		return fmt.Errorf("update agent info: %w", err)
	}

	server.Status = models.StatusOnline
	server.LatestMetric = &payload.Metric

	s.hub.Broadcast(ws.Message{
		Type:     ws.MsgMetricUpdate,
		ServerID: server.ID.String(),
		Payload: ws.MetricUpdatePayload{
			Server:    server,
			Metric:    &payload.Metric,
			Processes: payload.Processes,
			Services:  payload.Services,
		},
	})

	return nil
}
