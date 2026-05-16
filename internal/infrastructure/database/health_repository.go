package database

import (
	"context"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/lditzel94/plant-monitoring/internal/domain/health"
)

type PostgresHealthRepository struct {
	db *PostgresDB
}

func NewPostgresHealthRepository(db *PostgresDB) *PostgresHealthRepository {
	return &PostgresHealthRepository{db: db}
}

func (r *PostgresHealthRepository) Create(ctx context.Context, a *health.Assessment) error {
	_, err := r.db.pool.Exec(ctx, `
		INSERT INTO health_assessments (id, plant_id, timestamp, overall_score, status, insights, recommendations, image_analysis, sensor_analysis, confidence, model_version, created_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12)`,
		a.ID, a.PlantID, a.Timestamp, a.OverallScore, string(a.Status),
		marshalJSON(a.Insights), marshalJSON(a.Recommendations),
		marshalJSON(a.ImageAnalysis), marshalJSON(a.SensorAnalysis),
		a.Confidence, a.ModelVersion, a.CreatedAt,
	)
	if err != nil {
		return fmt.Errorf("insert health assessment: %w", err)
	}
	return nil
}

func (r *PostgresHealthRepository) GetByID(ctx context.Context, id string) (*health.Assessment, error) {
	row := r.db.pool.QueryRow(ctx, `
		SELECT id::text, plant_id::text, timestamp, overall_score, status, insights, recommendations, image_analysis, sensor_analysis, confidence, model_version, created_at
		FROM health_assessments WHERE id = $1`, id)
	return scanAssessment(row.Scan)
}

func (r *PostgresHealthRepository) GetLatest(ctx context.Context, plantID string) (*health.Assessment, error) {
	row := r.db.pool.QueryRow(ctx, `
		SELECT id::text, plant_id::text, timestamp, overall_score, status, insights, recommendations, image_analysis, sensor_analysis, confidence, model_version, created_at
		FROM health_assessments WHERE plant_id = $1 ORDER BY timestamp DESC LIMIT 1`, plantID)
	return scanAssessment(row.Scan)
}

func (r *PostgresHealthRepository) GetByPlantID(ctx context.Context, plantID string, filter health.AssessmentFilter) ([]*health.Assessment, error) {
	query := `SELECT id::text, plant_id::text, timestamp, overall_score, status, insights, recommendations, image_analysis, sensor_analysis, confidence, model_version, created_at
		FROM health_assessments WHERE plant_id = $1`
	args := []any{plantID}
	i := 2

	if filter.Status != nil {
		query += fmt.Sprintf(" AND status = $%d", i)
		args = append(args, string(*filter.Status))
		i++
	}
	if filter.StartDate != nil {
		query += fmt.Sprintf(" AND timestamp >= $%d", i)
		args = append(args, *filter.StartDate)
		i++
	}
	if filter.EndDate != nil {
		query += fmt.Sprintf(" AND timestamp <= $%d", i)
		args = append(args, *filter.EndDate)
		i++
	}

	limit := filter.Limit
	if limit <= 0 {
		limit = 50
	}
	query += fmt.Sprintf(" ORDER BY timestamp DESC LIMIT $%d OFFSET $%d", i, i+1)
	args = append(args, limit, filter.Offset)

	rows, err := r.db.pool.Query(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("get assessments by plant: %w", err)
	}
	defer rows.Close()

	var assessments []*health.Assessment
	for rows.Next() {
		a, err := scanAssessment(rows.Scan)
		if err != nil {
			return nil, err
		}
		assessments = append(assessments, a)
	}
	return assessments, rows.Err()
}

func (r *PostgresHealthRepository) GetTrend(ctx context.Context, plantID string, startTime, endTime time.Time) ([]*health.AssessmentSummary, error) {
	rows, err := r.db.pool.Query(ctx, `
		SELECT id::text, plant_id::text, timestamp, overall_score, status
		FROM health_assessments
		WHERE plant_id = $1 AND timestamp >= $2 AND timestamp <= $3
		ORDER BY timestamp ASC`, plantID, startTime, endTime)
	if err != nil {
		return nil, fmt.Errorf("get assessment trend: %w", err)
	}
	defer rows.Close()

	var summaries []*health.AssessmentSummary
	for rows.Next() {
		var s health.AssessmentSummary
		var status string
		if err := rows.Scan(&s.ID, &s.PlantID, &s.Timestamp, &s.OverallScore, &status); err != nil {
			return nil, fmt.Errorf("scan assessment summary: %w", err)
		}
		s.Status = health.Status(status)
		summaries = append(summaries, &s)
	}
	return summaries, rows.Err()
}

func scanAssessment(scan func(dest ...any) error) (*health.Assessment, error) {
	var a health.Assessment
	var status string
	var insightsJSON, recsJSON, imgJSON, sensorJSON []byte

	err := scan(
		&a.ID, &a.PlantID, &a.Timestamp, &a.OverallScore, &status,
		&insightsJSON, &recsJSON, &imgJSON, &sensorJSON,
		&a.Confidence, &a.ModelVersion, &a.CreatedAt,
	)
	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, nil
		}
		return nil, fmt.Errorf("scan assessment: %w", err)
	}

	a.Status = health.Status(status)
	if err := unmarshalJSON(insightsJSON, &a.Insights); err != nil {
		return nil, fmt.Errorf("unmarshal insights: %w", err)
	}
	if err := unmarshalJSON(recsJSON, &a.Recommendations); err != nil {
		return nil, fmt.Errorf("unmarshal recommendations: %w", err)
	}
	if err := unmarshalJSON(imgJSON, &a.ImageAnalysis); err != nil {
		return nil, fmt.Errorf("unmarshal image analysis: %w", err)
	}
	if err := unmarshalJSON(sensorJSON, &a.SensorAnalysis); err != nil {
		return nil, fmt.Errorf("unmarshal sensor analysis: %w", err)
	}
	return &a, nil
}
