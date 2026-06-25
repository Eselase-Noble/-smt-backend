package repository

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/vigil/backend/internal/models"
)

type MetricRepository struct {
	db *pgxpool.Pool
}

func NewMetricRepository(db *pgxpool.Pool) *MetricRepository {
	return &MetricRepository{db: db}
}

func (r *MetricRepository) Insert(ctx context.Context, m *models.Metric) error {
	query := `
		INSERT INTO metrics (time, server_id, cpu_usage, memory_used, memory_total,
			disk_used, disk_total, net_rx_bytes, net_tx_bytes, load_1m, load_5m, load_15m, uptime_seconds)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13)
	`
	_, err := r.db.Exec(ctx, query,
		m.Time, m.ServerID, m.CPUUsage, m.MemoryUsed, m.MemoryTotal,
		m.DiskUsed, m.DiskTotal, m.NetRxBytes, m.NetTxBytes,
		m.Load1m, m.Load5m, m.Load15m, m.UptimeSeconds,
	)
	return err
}

func (r *MetricRepository) GetLatest(ctx context.Context, serverID uuid.UUID) (*models.Metric, error) {
	query := `
		SELECT time, server_id, cpu_usage, memory_used, memory_total,
			disk_used, disk_total, net_rx_bytes, net_tx_bytes, load_1m, load_5m, load_15m, uptime_seconds
		FROM metrics
		WHERE server_id = $1
		ORDER BY time DESC
		LIMIT 1
	`
	m := &models.Metric{}
	err := r.db.QueryRow(ctx, query, serverID).Scan(
		&m.Time, &m.ServerID, &m.CPUUsage, &m.MemoryUsed, &m.MemoryTotal,
		&m.DiskUsed, &m.DiskTotal, &m.NetRxBytes, &m.NetTxBytes,
		&m.Load1m, &m.Load5m, &m.Load15m, &m.UptimeSeconds,
	)
	if err != nil {
		return nil, fmt.Errorf("get latest metric: %w", err)
	}
	return m, nil
}

func (r *MetricRepository) GetRange(ctx context.Context, q models.MetricQuery) ([]models.Metric, error) {
	bucketSize := resolutionToBucket(q.Resolution)
	query := fmt.Sprintf(`
		SELECT
			time_bucket('%s', time) AS time,
			server_id,
			AVG(cpu_usage) AS cpu_usage,
			AVG(memory_used)::bigint AS memory_used,
			MAX(memory_total)::bigint AS memory_total,
			AVG(disk_used)::bigint AS disk_used,
			MAX(disk_total)::bigint AS disk_total,
			AVG(net_rx_bytes)::bigint AS net_rx_bytes,
			AVG(net_tx_bytes)::bigint AS net_tx_bytes,
			AVG(load_1m) AS load_1m,
			AVG(load_5m) AS load_5m,
			AVG(load_15m) AS load_15m,
			AVG(uptime_seconds)::bigint AS uptime_seconds
		FROM metrics
		WHERE server_id = $1 AND time >= $2 AND time <= $3
		GROUP BY 1, 2
		ORDER BY 1 ASC
	`, bucketSize)

	rows, err := r.db.Query(ctx, query, q.ServerID, q.From, q.To)
	if err != nil {
		return nil, fmt.Errorf("get metric range: %w", err)
	}
	defer rows.Close()

	var metrics []models.Metric
	for rows.Next() {
		m := models.Metric{}
		if err := rows.Scan(
			&m.Time, &m.ServerID, &m.CPUUsage, &m.MemoryUsed, &m.MemoryTotal,
			&m.DiskUsed, &m.DiskTotal, &m.NetRxBytes, &m.NetTxBytes,
			&m.Load1m, &m.Load5m, &m.Load15m, &m.UptimeSeconds,
		); err != nil {
			return nil, err
		}
		metrics = append(metrics, m)
	}
	return metrics, rows.Err()
}

func (r *MetricRepository) InsertProcesses(ctx context.Context, procs []models.Process) error {
	if len(procs) == 0 {
		return nil
	}
	for _, p := range procs {
		_, err := r.db.Exec(ctx,
			`INSERT INTO processes (time, server_id, pid, name, cpu_percent, memory_percent, status)
			 VALUES ($1, $2, $3, $4, $5, $6, $7)`,
			p.Time, p.ServerID, p.PID, p.Name, p.CPUPercent, p.MemoryPercent, p.Status,
		)
		if err != nil {
			return err
		}
	}
	return nil
}

func (r *MetricRepository) GetLatestProcesses(ctx context.Context, serverID uuid.UUID) ([]models.Process, error) {
	// DISTINCT ON (pid) keeps only the most recent row per PID, preventing duplicate-key errors on the frontend
	latest := time.Now().Add(-30 * time.Second)
	rows, err := r.db.Query(ctx, `
		SELECT time, server_id, pid, name, cpu_percent, memory_percent, status
		FROM (
			SELECT DISTINCT ON (pid) time, server_id, pid, name, cpu_percent, memory_percent, status
			FROM processes
			WHERE server_id = $1 AND time >= $2
			ORDER BY pid, time DESC
		) latest
		ORDER BY cpu_percent DESC
		LIMIT 50
	`, serverID, latest)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var procs []models.Process
	for rows.Next() {
		p := models.Process{}
		if err := rows.Scan(&p.Time, &p.ServerID, &p.PID, &p.Name, &p.CPUPercent, &p.MemoryPercent, &p.Status); err != nil {
			return nil, err
		}
		procs = append(procs, p)
	}
	return procs, rows.Err()
}

func resolutionToBucket(r string) string {
	switch r {
	case "5m":
		return "5 minutes"
	case "1h":
		return "1 hour"
	case "1d":
		return "1 day"
	default:
		return "1 minute"
	}
}
