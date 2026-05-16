package database

import (
	"context"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/lditzel94/plant-monitoring/internal/domain/sensor"
)

type PostgresSensorReadingRepository struct {
	db *PostgresDB
}

func NewPostgresSensorReadingRepository(db *PostgresDB) *PostgresSensorReadingRepository {
	return &PostgresSensorReadingRepository{db: db}
}

func (r *PostgresSensorReadingRepository) Store(ctx context.Context, reading *sensor.Reading) error {
	_, err := r.db.pool.Exec(ctx, `
		INSERT INTO sensor_readings (id, plant_id, sensor_id, timestamp, temperature, humidity, light_level, soil_moisture, soil_ph, metadata)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10)`,
		reading.ID, reading.PlantID, reading.SensorID, reading.Timestamp,
		reading.Temperature, reading.Humidity, reading.LightLevel,
		reading.SoilMoisture, reading.SoilPH, marshalJSON(reading.Metadata),
	)
	if err != nil {
		return fmt.Errorf("insert sensor reading: %w", err)
	}
	return nil
}

func (r *PostgresSensorReadingRepository) StoreBatch(ctx context.Context, readings []*sensor.Reading) error {
	batch := &pgx.Batch{}
	for _, reading := range readings {
		batch.Queue(`
			INSERT INTO sensor_readings (id, plant_id, sensor_id, timestamp, temperature, humidity, light_level, soil_moisture, soil_ph, metadata)
			VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10)`,
			reading.ID, reading.PlantID, reading.SensorID, reading.Timestamp,
			reading.Temperature, reading.Humidity, reading.LightLevel,
			reading.SoilMoisture, reading.SoilPH, marshalJSON(reading.Metadata),
		)
	}
	results := r.db.pool.SendBatch(ctx, batch)
	defer results.Close()

	for range readings {
		if _, err := results.Exec(); err != nil {
			return fmt.Errorf("batch insert sensor reading: %w", err)
		}
	}
	return nil
}

func (r *PostgresSensorReadingRepository) GetLatest(ctx context.Context, plantID string) (*sensor.Reading, error) {
	row := r.db.pool.QueryRow(ctx, `
		SELECT id::text, plant_id::text, sensor_id::text, timestamp,
		       temperature, humidity, light_level, soil_moisture, soil_ph, metadata
		FROM sensor_readings
		WHERE plant_id = $1
		ORDER BY timestamp DESC LIMIT 1`, plantID)
	return scanReading(row.Scan)
}

func (r *PostgresSensorReadingRepository) Query(ctx context.Context, q sensor.TimeSeriesQuery) ([]*sensor.Reading, error) {
	args := []any{q.PlantID, q.StartTime, q.EndTime}
	query := `
		SELECT id::text, plant_id::text, sensor_id::text, timestamp,
		       temperature, humidity, light_level, soil_moisture, soil_ph, metadata
		FROM sensor_readings
		WHERE plant_id = $1 AND timestamp >= $2 AND timestamp <= $3`

	if q.SensorID != nil {
		args = append(args, *q.SensorID)
		query += fmt.Sprintf(" AND sensor_id = $%d", len(args))
	}

	query += " ORDER BY timestamp DESC"

	limit := q.Limit
	if limit <= 0 {
		limit = 500
	}
	args = append(args, limit)
	query += fmt.Sprintf(" LIMIT $%d", len(args))

	rows, err := r.db.pool.Query(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("query sensor readings: %w", err)
	}
	defer rows.Close()

	var readings []*sensor.Reading
	for rows.Next() {
		reading, err := scanReading(rows.Scan)
		if err != nil {
			return nil, err
		}
		readings = append(readings, reading)
	}
	return readings, rows.Err()
}

func (r *PostgresSensorReadingRepository) QueryAggregated(ctx context.Context, q sensor.TimeSeriesQuery) ([]*sensor.AggregatedReading, error) {
	rows, err := r.db.pool.Query(ctx, `
		SELECT plant_id::text,
		       date_trunc('hour', timestamp) AS bucket,
		       AVG(temperature), MIN(temperature), MAX(temperature),
		       AVG(humidity), AVG(light_level), AVG(soil_moisture),
		       COUNT(*) AS reading_count
		FROM sensor_readings
		WHERE plant_id = $1 AND timestamp >= $2 AND timestamp <= $3
		GROUP BY plant_id, bucket
		ORDER BY bucket DESC
		LIMIT $4`,
		q.PlantID, q.StartTime, q.EndTime, q.Limit,
	)
	if err != nil {
		return nil, fmt.Errorf("query aggregated readings: %w", err)
	}
	defer rows.Close()

	var results []*sensor.AggregatedReading
	for rows.Next() {
		var ar sensor.AggregatedReading
		err := rows.Scan(
			&ar.PlantID, &ar.Timestamp,
			&ar.AvgTemperature, &ar.MinTemperature, &ar.MaxTemperature,
			&ar.AvgHumidity, &ar.AvgLightLevel, &ar.AvgSoilMoisture,
			&ar.ReadingCount,
		)
		if err != nil {
			return nil, fmt.Errorf("scan aggregated reading: %w", err)
		}
		results = append(results, &ar)
	}
	return results, rows.Err()
}

func (r *PostgresSensorReadingRepository) DeleteOldReadings(ctx context.Context, olderThan int64) error {
	cutoff := time.Unix(olderThan, 0)
	_, err := r.db.pool.Exec(ctx, `DELETE FROM sensor_readings WHERE timestamp < $1`, cutoff)
	if err != nil {
		return fmt.Errorf("delete old readings: %w", err)
	}
	return nil
}

func scanReading(scan func(dest ...any) error) (*sensor.Reading, error) {
	var r sensor.Reading
	var meta []byte

	err := scan(
		&r.ID, &r.PlantID, &r.SensorID, &r.Timestamp,
		&r.Temperature, &r.Humidity, &r.LightLevel, &r.SoilMoisture, &r.SoilPH,
		&meta,
	)
	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, nil
		}
		return nil, fmt.Errorf("scan reading: %w", err)
	}

	if err := unmarshalJSON(meta, &r.Metadata); err != nil {
		return nil, fmt.Errorf("unmarshal reading metadata: %w", err)
	}
	return &r, nil
}
