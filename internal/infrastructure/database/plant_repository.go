package database

import (
	"context"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/lditzel94/plant-monitoring/internal/domain/plant"
)

type PostgresPlantRepository struct {
	db *PostgresDB
}

func NewPostgresPlantRepository(db *PostgresDB) *PostgresPlantRepository {
	return &PostgresPlantRepository{db: db}
}

func (r *PostgresPlantRepository) Create(ctx context.Context, p *plant.Plant) error {
	_, err := r.db.pool.Exec(ctx, `
		INSERT INTO plants (id, species_id, name, location, acquired_at, status, metadata, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)`,
		p.ID, p.SpeciesID, p.Name, p.Location, p.AcquiredAt,
		string(p.Status), marshalJSON(p.Metadata), p.CreatedAt, p.UpdatedAt,
	)
	if err != nil {
		return fmt.Errorf("insert plant: %w", err)
	}
	return nil
}

func (r *PostgresPlantRepository) GetByID(ctx context.Context, id string) (*plant.Plant, error) {
	row := r.db.pool.QueryRow(ctx, `
		SELECT id::text, species_id::text, name, location, acquired_at, status, metadata, created_at, updated_at
		FROM plants WHERE id = $1`, id)
	return scanPlant(row.Scan)
}

func (r *PostgresPlantRepository) Update(ctx context.Context, p *plant.Plant) error {
	_, err := r.db.pool.Exec(ctx, `
		UPDATE plants SET species_id=$2, name=$3, location=$4, acquired_at=$5, status=$6, metadata=$7, updated_at=$8
		WHERE id=$1`,
		p.ID, p.SpeciesID, p.Name, p.Location, p.AcquiredAt,
		string(p.Status), marshalJSON(p.Metadata), time.Now(),
	)
	if err != nil {
		return fmt.Errorf("update plant: %w", err)
	}
	return nil
}

func (r *PostgresPlantRepository) Delete(ctx context.Context, id string) error {
	_, err := r.db.pool.Exec(ctx, `DELETE FROM plants WHERE id = $1`, id)
	if err != nil {
		return fmt.Errorf("delete plant: %w", err)
	}
	return nil
}

func (r *PostgresPlantRepository) List(ctx context.Context, filter plant.ListFilter) ([]*plant.Plant, error) {
	query := `SELECT id::text, species_id::text, name, location, acquired_at, status, metadata, created_at, updated_at
		FROM plants WHERE 1=1`
	args := []any{}
	i := 1

	if filter.Status != nil {
		query += fmt.Sprintf(" AND status = $%d", i)
		args = append(args, string(*filter.Status))
		i++
	}
	if filter.Location != nil {
		query += fmt.Sprintf(" AND location = $%d", i)
		args = append(args, *filter.Location)
		i++
	}

	limit := filter.Limit
	if limit <= 0 {
		limit = 50
	}
	query += fmt.Sprintf(" ORDER BY created_at DESC LIMIT $%d OFFSET $%d", i, i+1)
	args = append(args, limit, filter.Offset)

	rows, err := r.db.pool.Query(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("list plants: %w", err)
	}
	defer rows.Close()

	var plants []*plant.Plant
	for rows.Next() {
		p, err := scanPlant(rows.Scan)
		if err != nil {
			return nil, err
		}
		plants = append(plants, p)
	}
	return plants, rows.Err()
}

func (r *PostgresPlantRepository) GetByLocation(ctx context.Context, location string) ([]*plant.Plant, error) {
	rows, err := r.db.pool.Query(ctx, `
		SELECT id::text, species_id::text, name, location, acquired_at, status, metadata, created_at, updated_at
		FROM plants WHERE location = $1 ORDER BY name`, location)
	if err != nil {
		return nil, fmt.Errorf("get plants by location: %w", err)
	}
	defer rows.Close()

	var plants []*plant.Plant
	for rows.Next() {
		p, err := scanPlant(rows.Scan)
		if err != nil {
			return nil, err
		}
		plants = append(plants, p)
	}
	return plants, rows.Err()
}

func scanPlant(scan func(dest ...any) error) (*plant.Plant, error) {
	var p plant.Plant
	var status string
	var meta []byte

	err := scan(&p.ID, &p.SpeciesID, &p.Name, &p.Location, &p.AcquiredAt, &status, &meta, &p.CreatedAt, &p.UpdatedAt)
	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, nil
		}
		return nil, fmt.Errorf("scan plant: %w", err)
	}

	p.Status = plant.Status(status)
	if err := unmarshalJSON(meta, &p.Metadata); err != nil {
		return nil, fmt.Errorf("unmarshal plant metadata: %w", err)
	}
	return &p, nil
}
