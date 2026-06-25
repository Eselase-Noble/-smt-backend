package repository

import (
	"context"
	"fmt"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/vigil/backend/internal/models"
)

type ServerRepository struct {
	db *pgxpool.Pool
}

func NewServerRepository(db *pgxpool.Pool) *ServerRepository {
	return &ServerRepository{db: db}
}

func (r *ServerRepository) Create(ctx context.Context, s *models.Server) error {
	query := `
		INSERT INTO servers (id, name, hostname, ip_address, agent_token, status, os, arch, tags, created_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, NOW())
	`
	_, err := r.db.Exec(ctx, query,
		s.ID, s.Name, s.Hostname, s.IPAddress, s.AgentToken,
		s.Status, s.OS, s.Arch, s.Tags,
	)
	return err
}

func (r *ServerRepository) GetAll(ctx context.Context) ([]*models.Server, error) {
	query := `
		SELECT id, name, hostname, ip_address, agent_token, status, os, arch, tags, last_seen, created_at
		FROM servers
		ORDER BY name ASC
	`
	rows, err := r.db.Query(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("list servers: %w", err)
	}
	defer rows.Close()

	var servers []*models.Server
	for rows.Next() {
		s := &models.Server{}
		if err := rows.Scan(
			&s.ID, &s.Name, &s.Hostname, &s.IPAddress, &s.AgentToken,
			&s.Status, &s.OS, &s.Arch, &s.Tags, &s.LastSeen, &s.CreatedAt,
		); err != nil {
			return nil, err
		}
		servers = append(servers, s)
	}
	return servers, rows.Err()
}

func (r *ServerRepository) GetByID(ctx context.Context, id uuid.UUID) (*models.Server, error) {
	query := `
		SELECT id, name, hostname, ip_address, agent_token, status, os, arch, tags, last_seen, created_at
		FROM servers WHERE id = $1
	`
	s := &models.Server{}
	err := r.db.QueryRow(ctx, query, id).Scan(
		&s.ID, &s.Name, &s.Hostname, &s.IPAddress, &s.AgentToken,
		&s.Status, &s.OS, &s.Arch, &s.Tags, &s.LastSeen, &s.CreatedAt,
	)
	if err != nil {
		return nil, fmt.Errorf("get server: %w", err)
	}
	return s, nil
}

func (r *ServerRepository) GetByAgentToken(ctx context.Context, token string) (*models.Server, error) {
	query := `
		SELECT id, name, hostname, ip_address, agent_token, status, os, arch, tags, last_seen, created_at
		FROM servers WHERE agent_token = $1
	`
	s := &models.Server{}
	err := r.db.QueryRow(ctx, query, token).Scan(
		&s.ID, &s.Name, &s.Hostname, &s.IPAddress, &s.AgentToken,
		&s.Status, &s.OS, &s.Arch, &s.Tags, &s.LastSeen, &s.CreatedAt,
	)
	if err != nil {
		return nil, fmt.Errorf("get server by token: %w", err)
	}
	return s, nil
}

func (r *ServerRepository) UpdateStatus(ctx context.Context, id uuid.UUID, status models.ServerStatus) error {
	_, err := r.db.Exec(ctx,
		`UPDATE servers SET status = $1, last_seen = NOW() WHERE id = $2`,
		status, id,
	)
	return err
}

func (r *ServerRepository) UpdateAgentInfo(ctx context.Context, id uuid.UUID, info models.AgentInfo) error {
	_, err := r.db.Exec(ctx,
		`UPDATE servers SET hostname = $1, ip_address = $2, os = $3, arch = $4, last_seen = NOW(), status = 'online' WHERE id = $5`,
		info.Hostname, info.IPAddress, info.OS, info.Arch, id,
	)
	return err
}

func (r *ServerRepository) Delete(ctx context.Context, id uuid.UUID) error {
	_, err := r.db.Exec(ctx, `DELETE FROM servers WHERE id = $1`, id)
	return err
}

func (r *ServerRepository) MarkOfflineIfStale(ctx context.Context) error {
	_, err := r.db.Exec(ctx, `
		UPDATE servers SET status = 'offline'
		WHERE status = 'online' AND last_seen < NOW() - INTERVAL '2 minutes'
	`)
	return err
}
