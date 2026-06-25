package services

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"fmt"

	"github.com/google/uuid"
	"github.com/vigil/backend/internal/models"
	"github.com/vigil/backend/internal/repository"
)

type ServerService struct {
	serverRepo  *repository.ServerRepository
	metricRepo  *repository.MetricRepository
	serviceRepo *repository.ServiceRepository
}

func NewServerService(sr *repository.ServerRepository, mr *repository.MetricRepository, svr *repository.ServiceRepository) *ServerService {
	return &ServerService{serverRepo: sr, metricRepo: mr, serviceRepo: svr}
}

func (s *ServerService) Create(ctx context.Context, input models.CreateServerInput) (*models.Server, error) {
	token, err := generateToken(32)
	if err != nil {
		return nil, fmt.Errorf("generate token: %w", err)
	}

	tags := input.Tags
	if tags == nil {
		tags = []string{}
	}
	server := &models.Server{
		ID:         uuid.New(),
		Name:       input.Name,
		AgentToken: token,
		Status:     models.StatusUnknown,
		Tags:       tags,
	}

	if err := s.serverRepo.Create(ctx, server); err != nil {
		return nil, err
	}

	return server, nil
}

func (s *ServerService) GetAll(ctx context.Context) ([]*models.Server, error) {
	servers, err := s.serverRepo.GetAll(ctx)
	if err != nil {
		return nil, err
	}

	for _, srv := range servers {
		metric, err := s.metricRepo.GetLatest(ctx, srv.ID)
		if err == nil {
			srv.LatestMetric = metric
		}
	}

	return servers, nil
}

func (s *ServerService) GetByID(ctx context.Context, id uuid.UUID) (*models.Server, error) {
	srv, err := s.serverRepo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}

	metric, err := s.metricRepo.GetLatest(ctx, srv.ID)
	if err == nil {
		srv.LatestMetric = metric
	}

	return srv, nil
}

func (s *ServerService) Delete(ctx context.Context, id uuid.UUID) error {
	return s.serverRepo.Delete(ctx, id)
}

func (s *ServerService) GetMetricsRange(ctx context.Context, q models.MetricQuery) ([]models.Metric, error) {
	return s.metricRepo.GetRange(ctx, q)
}

func (s *ServerService) GetProcesses(ctx context.Context, serverID uuid.UUID) ([]models.Process, error) {
	return s.metricRepo.GetLatestProcesses(ctx, serverID)
}

func (s *ServerService) GetServices(ctx context.Context, serverID uuid.UUID) ([]models.Service, error) {
	return s.serviceRepo.GetByServer(ctx, serverID)
}

func generateToken(n int) (string, error) {
	b := make([]byte, n)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return hex.EncodeToString(b), nil
}
