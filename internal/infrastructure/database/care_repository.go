package database

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5"

	"github.com/lditzel94/plant-monitoring/internal/domain/care"
)

type PostgresCareRepository struct {
	db *PostgresDB
}

func NewPostgresCareRepository(db *PostgresDB) *PostgresCareRepository {
	return &PostgresCareRepository{db: db}
}

func (r *PostgresCareRepository) Create(ctx context.Context, e *care.Event) error {
	var amountValue *float64
	var amountUnit *string
	if e.Amount != nil {
		amountValue = &e.Amount.Value
		amountUnit = &e.Amount.Unit
	}

	_, err := r.db.pool.Exec(ctx, `
		INSERT INTO care_events (id, plant_id, type, performed_at, performed_by, notes, amount_value, amount_unit, metadata, created_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10)`,
		e.ID, e.PlantID, string(e.Type), e.PerformedAt, e.PerformedBy,
		e.Notes, amountValue, amountUnit, marshalJSON(e.Metadata), e.CreatedAt,
	)
	if err != nil {
		return fmt.Errorf("insert care event: %w", err)
	}
	return nil
}

func (r *PostgresCareRepository) GetByID(ctx context.Context, id string) (*care.Event, error) {
	row := r.db.pool.QueryRow(ctx, `
		SELECT id::text, plant_id::text, type, performed_at, performed_by, notes, amount_value, amount_unit, metadata, created_at
		FROM care_events WHERE id = $1`, id)
	return scanCareEvent(row.Scan)
}

func (r *PostgresCareRepository) GetByPlantID(ctx context.Context, plantID string, filter care.EventFilter) ([]*care.Event, error) {
	query := `SELECT id::text, plant_id::text, type, performed_at, performed_by, notes, amount_value, amount_unit, metadata, created_at
		FROM care_events WHERE plant_id = $1`
	args := []any{plantID}
	i := 2

	if filter.EventType != nil {
		query += fmt.Sprintf(" AND type = $%d", i)
		args = append(args, string(*filter.EventType))
		i++
	}
	if filter.StartDate != nil {
		query += fmt.Sprintf(" AND performed_at >= $%d", i)
		args = append(args, *filter.StartDate)
		i++
	}
	if filter.EndDate != nil {
		query += fmt.Sprintf(" AND performed_at <= $%d", i)
		args = append(args, *filter.EndDate)
		i++
	}

	limit := filter.Limit
	if limit <= 0 {
		limit = 50
	}
	query += fmt.Sprintf(" ORDER BY performed_at DESC LIMIT $%d OFFSET $%d", i, i+1)
	args = append(args, limit, filter.Offset)

	rows, err := r.db.pool.Query(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("get care events by plant: %w", err)
	}
	defer rows.Close()

	var events []*care.Event
	for rows.Next() {
		e, err := scanCareEvent(rows.Scan)
		if err != nil {
			return nil, err
		}
		events = append(events, e)
	}
	return events, rows.Err()
}

func (r *PostgresCareRepository) GetRecent(ctx context.Context, limit int) ([]*care.Event, error) {
	rows, err := r.db.pool.Query(ctx, `
		SELECT id::text, plant_id::text, type, performed_at, performed_by, notes, amount_value, amount_unit, metadata, created_at
		FROM care_events ORDER BY performed_at DESC LIMIT $1`, limit)
	if err != nil {
		return nil, fmt.Errorf("get recent care events: %w", err)
	}
	defer rows.Close()

	var events []*care.Event
	for rows.Next() {
		e, err := scanCareEvent(rows.Scan)
		if err != nil {
			return nil, err
		}
		events = append(events, e)
	}
	return events, rows.Err()
}

func (r *PostgresCareRepository) Delete(ctx context.Context, id string) error {
	_, err := r.db.pool.Exec(ctx, `DELETE FROM care_events WHERE id = $1`, id)
	if err != nil {
		return fmt.Errorf("delete care event: %w", err)
	}
	return nil
}

func scanCareEvent(scan func(dest ...any) error) (*care.Event, error) {
	var e care.Event
	var eventType string
	var amountValue *float64
	var amountUnit *string
	var meta []byte

	err := scan(
		&e.ID, &e.PlantID, &eventType, &e.PerformedAt, &e.PerformedBy,
		&e.Notes, &amountValue, &amountUnit, &meta, &e.CreatedAt,
	)
	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, nil
		}
		return nil, fmt.Errorf("scan care event: %w", err)
	}

	e.Type = care.EventType(eventType)
	if amountValue != nil && amountUnit != nil {
		e.Amount = &care.Amount{Value: *amountValue, Unit: *amountUnit}
	}
	if err := unmarshalJSON(meta, &e.Metadata); err != nil {
		return nil, fmt.Errorf("unmarshal care event metadata: %w", err)
	}
	return &e, nil
}
