package database

import (
	"context"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/lditzel94/plant-monitoring/internal/domain/sensor"
)

type PostgresSensorDeviceRepository struct {
	db *PostgresDB
}

func NewPostgresSensorDeviceRepository(db *PostgresDB) *PostgresSensorDeviceRepository {
	return &PostgresSensorDeviceRepository{db: db}
}

func (r *PostgresSensorDeviceRepository) Create(ctx context.Context, s *sensor.Sensor) error {
	_, err := r.db.pool.Exec(ctx, `
		INSERT INTO sensors (id, plant_id, type, device_id, location, is_active, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8)`,
		s.ID, s.PlantID, string(s.Type), s.DeviceID,
		s.Location, s.IsActive, s.CreatedAt, s.UpdatedAt,
	)
	if err != nil {
		return fmt.Errorf("insert sensor: %w", err)
	}
	return nil
}

func (r *PostgresSensorDeviceRepository) GetByID(ctx context.Context, id string) (*sensor.Sensor, error) {
	row := r.db.pool.QueryRow(ctx, `
		SELECT id::text, plant_id::text, type, device_id, location, is_active, last_reading_at, created_at, updated_at
		FROM sensors WHERE id = $1`, id)
	return scanSensor(row.Scan)
}

func (r *PostgresSensorDeviceRepository) GetByPlantID(ctx context.Context, plantID string) ([]*sensor.Sensor, error) {
	rows, err := r.db.pool.Query(ctx, `
		SELECT id::text, plant_id::text, type, device_id, location, is_active, last_reading_at, created_at, updated_at
		FROM sensors WHERE plant_id = $1 ORDER BY created_at`, plantID)
	if err != nil {
		return nil, fmt.Errorf("get sensors by plant: %w", err)
	}
	defer rows.Close()

	var sensors []*sensor.Sensor
	for rows.Next() {
		s, err := scanSensor(rows.Scan)
		if err != nil {
			return nil, err
		}
		sensors = append(sensors, s)
	}
	return sensors, rows.Err()
}

func (r *PostgresSensorDeviceRepository) GetByDeviceID(ctx context.Context, deviceID string) (*sensor.Sensor, error) {
	row := r.db.pool.QueryRow(ctx, `
		SELECT id::text, plant_id::text, type, device_id, location, is_active, last_reading_at, created_at, updated_at
		FROM sensors WHERE device_id = $1`, deviceID)
	return scanSensor(row.Scan)
}

func (r *PostgresSensorDeviceRepository) Update(ctx context.Context, s *sensor.Sensor) error {
	_, err := r.db.pool.Exec(ctx, `
		UPDATE sensors SET plant_id=$2, type=$3, device_id=$4, location=$5, is_active=$6, updated_at=$7
		WHERE id=$1`,
		s.ID, s.PlantID, string(s.Type), s.DeviceID, s.Location, s.IsActive, time.Now(),
	)
	if err != nil {
		return fmt.Errorf("update sensor: %w", err)
	}
	return nil
}

func (r *PostgresSensorDeviceRepository) UpdateLastReading(ctx context.Context, sensorID string) error {
	_, err := r.db.pool.Exec(ctx, `
		UPDATE sensors SET last_reading_at = NOW(), updated_at = NOW() WHERE id = $1`, sensorID)
	if err != nil {
		return fmt.Errorf("update sensor last reading: %w", err)
	}
	return nil
}

func (r *PostgresSensorDeviceRepository) Delete(ctx context.Context, id string) error {
	_, err := r.db.pool.Exec(ctx, `DELETE FROM sensors WHERE id = $1`, id)
	if err != nil {
		return fmt.Errorf("delete sensor: %w", err)
	}
	return nil
}

func scanSensor(scan func(dest ...any) error) (*sensor.Sensor, error) {
	var s sensor.Sensor
	var sType string
	var lastReadingAt pgtype.Timestamptz

	err := scan(
		&s.ID, &s.PlantID, &sType, &s.DeviceID,
		&s.Location, &s.IsActive, &lastReadingAt, &s.CreatedAt, &s.UpdatedAt,
	)
	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, nil
		}
		return nil, fmt.Errorf("scan sensor: %w", err)
	}

	s.Type = sensor.SensorType(sType)
	s.LastReadingAt = fromPGTimestamp(lastReadingAt)
	return &s, nil
}
