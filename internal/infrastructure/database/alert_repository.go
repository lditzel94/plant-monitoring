package database

import (
	"context"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/lditzel94/plant-monitoring/internal/domain/alert"
)

type PostgresAlertRepository struct {
	db *PostgresDB
}

func NewPostgresAlertRepository(db *PostgresDB) *PostgresAlertRepository {
	return &PostgresAlertRepository{db: db}
}

func (r *PostgresAlertRepository) Create(ctx context.Context, a *alert.Alert) error {
	_, err := r.db.pool.Exec(ctx, `
		INSERT INTO alerts (id, plant_id, type, severity, title, description, triggered_at, status, metadata, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11)`,
		a.ID, a.PlantID, string(a.Type), string(a.Severity),
		a.Title, a.Description, a.TriggeredAt, string(a.Status),
		marshalJSON(a.Metadata), a.CreatedAt, a.UpdatedAt,
	)
	if err != nil {
		return fmt.Errorf("insert alert: %w", err)
	}
	return nil
}

func (r *PostgresAlertRepository) GetByID(ctx context.Context, id string) (*alert.Alert, error) {
	row := r.db.pool.QueryRow(ctx, `
		SELECT id::text, plant_id::text, type, severity, title, description, triggered_at, resolved_at, status, metadata, created_at, updated_at
		FROM alerts WHERE id = $1`, id)
	return scanAlert(row.Scan)
}

func (r *PostgresAlertRepository) GetByPlantID(ctx context.Context, plantID string, filter alert.AlertFilter) ([]*alert.Alert, error) {
	query := `SELECT id::text, plant_id::text, type, severity, title, description, triggered_at, resolved_at, status, metadata, created_at, updated_at
		FROM alerts WHERE plant_id = $1`
	args := []any{plantID}
	i := 2

	if filter.Status != nil {
		query += fmt.Sprintf(" AND status = $%d", i)
		args = append(args, string(*filter.Status))
		i++
	}
	if filter.Severity != nil {
		query += fmt.Sprintf(" AND severity = $%d", i)
		args = append(args, string(*filter.Severity))
		i++
	}
	if filter.StartDate != nil {
		query += fmt.Sprintf(" AND triggered_at >= $%d", i)
		args = append(args, *filter.StartDate)
		i++
	}
	if filter.EndDate != nil {
		query += fmt.Sprintf(" AND triggered_at <= $%d", i)
		args = append(args, *filter.EndDate)
		i++
	}

	limit := filter.Limit
	if limit <= 0 {
		limit = 50
	}
	query += fmt.Sprintf(" ORDER BY triggered_at DESC LIMIT $%d OFFSET $%d", i, i+1)
	args = append(args, limit, filter.Offset)

	rows, err := r.db.pool.Query(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("get alerts by plant: %w", err)
	}
	defer rows.Close()

	var alerts []*alert.Alert
	for rows.Next() {
		a, err := scanAlert(rows.Scan)
		if err != nil {
			return nil, err
		}
		alerts = append(alerts, a)
	}
	return alerts, rows.Err()
}

func (r *PostgresAlertRepository) GetActive(ctx context.Context) ([]*alert.Alert, error) {
	rows, err := r.db.pool.Query(ctx, `
		SELECT id::text, plant_id::text, type, severity, title, description, triggered_at, resolved_at, status, metadata, created_at, updated_at
		FROM alerts WHERE status = 'active' ORDER BY triggered_at DESC`)
	if err != nil {
		return nil, fmt.Errorf("get active alerts: %w", err)
	}
	defer rows.Close()

	var alerts []*alert.Alert
	for rows.Next() {
		a, err := scanAlert(rows.Scan)
		if err != nil {
			return nil, err
		}
		alerts = append(alerts, a)
	}
	return alerts, rows.Err()
}

func (r *PostgresAlertRepository) Update(ctx context.Context, a *alert.Alert) error {
	_, err := r.db.pool.Exec(ctx, `
		UPDATE alerts SET type=$2, severity=$3, title=$4, description=$5, status=$6, resolved_at=$7, metadata=$8, updated_at=$9
		WHERE id=$1`,
		a.ID, string(a.Type), string(a.Severity),
		a.Title, a.Description, string(a.Status),
		toPGTimestamp(a.ResolvedAt), marshalJSON(a.Metadata), time.Now(),
	)
	if err != nil {
		return fmt.Errorf("update alert: %w", err)
	}
	return nil
}

func (r *PostgresAlertRepository) Resolve(ctx context.Context, id string) error {
	_, err := r.db.pool.Exec(ctx, `
		UPDATE alerts SET status='resolved', resolved_at=NOW(), updated_at=NOW() WHERE id=$1`, id)
	if err != nil {
		return fmt.Errorf("resolve alert: %w", err)
	}
	return nil
}

func (r *PostgresAlertRepository) Dismiss(ctx context.Context, id string) error {
	_, err := r.db.pool.Exec(ctx, `
		UPDATE alerts SET status='dismissed', updated_at=NOW() WHERE id=$1`, id)
	if err != nil {
		return fmt.Errorf("dismiss alert: %w", err)
	}
	return nil
}

func scanAlert(scan func(dest ...any) error) (*alert.Alert, error) {
	var a alert.Alert
	var aType, severity, status string
	var resolvedAt pgtype.Timestamptz
	var meta []byte

	err := scan(
		&a.ID, &a.PlantID, &aType, &severity,
		&a.Title, &a.Description, &a.TriggeredAt, &resolvedAt, &status,
		&meta, &a.CreatedAt, &a.UpdatedAt,
	)
	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, nil
		}
		return nil, fmt.Errorf("scan alert: %w", err)
	}

	a.Type = alert.Type(aType)
	a.Severity = alert.Severity(severity)
	a.Status = alert.Status(status)
	a.ResolvedAt = fromPGTimestamp(resolvedAt)
	if err := unmarshalJSON(meta, &a.Metadata); err != nil {
		return nil, fmt.Errorf("unmarshal alert metadata: %w", err)
	}
	return &a, nil
}
