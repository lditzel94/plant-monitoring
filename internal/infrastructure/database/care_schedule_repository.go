package database

import (
	"context"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/lditzel94/plant-monitoring/internal/domain/care"
)

type PostgresCareScheduleRepository struct {
	db *PostgresDB
}

func NewPostgresCareScheduleRepository(db *PostgresDB) *PostgresCareScheduleRepository {
	return &PostgresCareScheduleRepository{db: db}
}

func (r *PostgresCareScheduleRepository) Create(ctx context.Context, s *care.Schedule) error {
	var amountValue *float64
	var amountUnit *string
	if s.Amount != nil {
		amountValue = &s.Amount.Value
		amountUnit = &s.Amount.Unit
	}

	_, err := r.db.pool.Exec(ctx, `
		INSERT INTO care_schedules (id, plant_id, event_type, frequency_interval, frequency_unit, amount_value, amount_unit, is_active, next_due_at, last_done_at, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12)`,
		s.ID, s.PlantID, string(s.EventType),
		s.Frequency.Interval, s.Frequency.Unit,
		amountValue, amountUnit, s.IsActive,
		toPGTimestamp(s.NextDueAt), toPGTimestamp(s.LastDoneAt),
		s.CreatedAt, s.UpdatedAt,
	)
	if err != nil {
		return fmt.Errorf("insert care schedule: %w", err)
	}
	return nil
}

func (r *PostgresCareScheduleRepository) GetByID(ctx context.Context, id string) (*care.Schedule, error) {
	row := r.db.pool.QueryRow(ctx, `
		SELECT id::text, plant_id::text, event_type, frequency_interval, frequency_unit, amount_value, amount_unit, is_active, next_due_at, last_done_at, created_at, updated_at
		FROM care_schedules WHERE id = $1`, id)
	return scanSchedule(row.Scan)
}

func (r *PostgresCareScheduleRepository) GetByPlantID(ctx context.Context, plantID string) ([]*care.Schedule, error) {
	rows, err := r.db.pool.Query(ctx, `
		SELECT id::text, plant_id::text, event_type, frequency_interval, frequency_unit, amount_value, amount_unit, is_active, next_due_at, last_done_at, created_at, updated_at
		FROM care_schedules WHERE plant_id = $1 ORDER BY event_type`, plantID)
	if err != nil {
		return nil, fmt.Errorf("get schedules by plant: %w", err)
	}
	defer rows.Close()

	var schedules []*care.Schedule
	for rows.Next() {
		s, err := scanSchedule(rows.Scan)
		if err != nil {
			return nil, err
		}
		schedules = append(schedules, s)
	}
	return schedules, rows.Err()
}

func (r *PostgresCareScheduleRepository) GetDue(ctx context.Context, before time.Time) ([]*care.Schedule, error) {
	rows, err := r.db.pool.Query(ctx, `
		SELECT id::text, plant_id::text, event_type, frequency_interval, frequency_unit, amount_value, amount_unit, is_active, next_due_at, last_done_at, created_at, updated_at
		FROM care_schedules WHERE is_active = TRUE AND next_due_at <= $1 ORDER BY next_due_at`, before)
	if err != nil {
		return nil, fmt.Errorf("get due schedules: %w", err)
	}
	defer rows.Close()

	var schedules []*care.Schedule
	for rows.Next() {
		s, err := scanSchedule(rows.Scan)
		if err != nil {
			return nil, err
		}
		schedules = append(schedules, s)
	}
	return schedules, rows.Err()
}

func (r *PostgresCareScheduleRepository) Update(ctx context.Context, s *care.Schedule) error {
	var amountValue *float64
	var amountUnit *string
	if s.Amount != nil {
		amountValue = &s.Amount.Value
		amountUnit = &s.Amount.Unit
	}

	_, err := r.db.pool.Exec(ctx, `
		UPDATE care_schedules SET event_type=$2, frequency_interval=$3, frequency_unit=$4,
		amount_value=$5, amount_unit=$6, is_active=$7, next_due_at=$8, last_done_at=$9, updated_at=$10
		WHERE id=$1`,
		s.ID, string(s.EventType), s.Frequency.Interval, s.Frequency.Unit,
		amountValue, amountUnit, s.IsActive,
		toPGTimestamp(s.NextDueAt), toPGTimestamp(s.LastDoneAt), time.Now(),
	)
	if err != nil {
		return fmt.Errorf("update care schedule: %w", err)
	}
	return nil
}

func (r *PostgresCareScheduleRepository) Delete(ctx context.Context, id string) error {
	_, err := r.db.pool.Exec(ctx, `DELETE FROM care_schedules WHERE id = $1`, id)
	if err != nil {
		return fmt.Errorf("delete care schedule: %w", err)
	}
	return nil
}

func scanSchedule(scan func(dest ...any) error) (*care.Schedule, error) {
	var s care.Schedule
	var eventType string
	var amountValue *float64
	var amountUnit *string
	var nextDueAt, lastDoneAt pgtype.Timestamptz

	err := scan(
		&s.ID, &s.PlantID, &eventType,
		&s.Frequency.Interval, &s.Frequency.Unit,
		&amountValue, &amountUnit, &s.IsActive,
		&nextDueAt, &lastDoneAt,
		&s.CreatedAt, &s.UpdatedAt,
	)
	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, nil
		}
		return nil, fmt.Errorf("scan care schedule: %w", err)
	}

	s.EventType = care.EventType(eventType)
	if amountValue != nil && amountUnit != nil {
		s.Amount = &care.Amount{Value: *amountValue, Unit: *amountUnit}
	}
	s.NextDueAt = fromPGTimestamp(nextDueAt)
	s.LastDoneAt = fromPGTimestamp(lastDoneAt)
	return &s, nil
}
