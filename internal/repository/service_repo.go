package repository

import (
	"context"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/vigil/backend/internal/models"
)

type ServiceRepository struct {
	db *pgxpool.Pool
}

func NewServiceRepository(db *pgxpool.Pool) *ServiceRepository {
	return &ServiceRepository{db: db}
}

func (r *ServiceRepository) Upsert(ctx context.Context, services []models.Service) error {
	if len(services) == 0 {
		return nil
	}
	for _, s := range services {
		_, err := r.db.Exec(ctx, `
			INSERT INTO server_services
				(server_id, name, load_state, active_state, sub_state, description, pid, cpu_percent, memory_bytes, updated_at)
			VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,NOW())
			ON CONFLICT (server_id, name) DO UPDATE SET
				load_state   = EXCLUDED.load_state,
				active_state = EXCLUDED.active_state,
				sub_state    = EXCLUDED.sub_state,
				description  = EXCLUDED.description,
				pid          = EXCLUDED.pid,
				cpu_percent  = EXCLUDED.cpu_percent,
				memory_bytes = EXCLUDED.memory_bytes,
				updated_at   = NOW()
		`, s.ServerID, s.Name, s.LoadState, s.ActiveState, s.SubState,
			s.Description, s.PID, s.CPUPercent, s.MemoryBytes)
		if err != nil {
			return err
		}
	}
	return nil
}

func (r *ServiceRepository) GetByServer(ctx context.Context, serverID uuid.UUID) ([]models.Service, error) {
	rows, err := r.db.Query(ctx, `
		SELECT server_id, name, load_state, active_state, sub_state, description, pid, cpu_percent, memory_bytes, updated_at
		FROM server_services
		WHERE server_id = $1
		ORDER BY
			CASE active_state WHEN 'active' THEN 0 WHEN 'activating' THEN 1 ELSE 2 END,
			cpu_percent DESC,
			name ASC
	`, serverID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var services []models.Service
	for rows.Next() {
		s := models.Service{}
		if err := rows.Scan(&s.ServerID, &s.Name, &s.LoadState, &s.ActiveState, &s.SubState,
			&s.Description, &s.PID, &s.CPUPercent, &s.MemoryBytes, &s.UpdatedAt); err != nil {
			return nil, err
		}
		services = append(services, s)
	}
	return services, rows.Err()
}
