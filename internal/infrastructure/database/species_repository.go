package database

import (
	"context"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/lditzel94/plant-monitoring/internal/domain/plant"
)

type PostgresSpeciesRepository struct {
	db *PostgresDB
}

func NewPostgresSpeciesRepository(db *PostgresDB) *PostgresSpeciesRepository {
	return &PostgresSpeciesRepository{db: db}
}

func (r *PostgresSpeciesRepository) Create(ctx context.Context, s *plant.PlantSpecies) error {
	_, err := r.db.pool.Exec(ctx, `
		INSERT INTO plant_species (id, scientific_name, common_names, care_instructions, optimal_conditions, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7)`,
		s.ID, s.ScientificName, s.CommonNames,
		marshalJSON(s.CareInstructions), marshalJSON(s.OptimalConditions),
		s.CreatedAt, s.UpdatedAt,
	)
	if err != nil {
		return fmt.Errorf("insert species: %w", err)
	}
	return nil
}

func (r *PostgresSpeciesRepository) GetByID(ctx context.Context, id string) (*plant.PlantSpecies, error) {
	row := r.db.pool.QueryRow(ctx, `
		SELECT id::text, scientific_name, common_names, care_instructions, optimal_conditions, created_at, updated_at
		FROM plant_species WHERE id = $1`, id)
	return scanSpecies(row.Scan)
}

func (r *PostgresSpeciesRepository) GetByScientificName(ctx context.Context, name string) (*plant.PlantSpecies, error) {
	row := r.db.pool.QueryRow(ctx, `
		SELECT id::text, scientific_name, common_names, care_instructions, optimal_conditions, created_at, updated_at
		FROM plant_species WHERE scientific_name = $1`, name)
	return scanSpecies(row.Scan)
}

func (r *PostgresSpeciesRepository) List(ctx context.Context) ([]*plant.PlantSpecies, error) {
	rows, err := r.db.pool.Query(ctx, `
		SELECT id::text, scientific_name, common_names, care_instructions, optimal_conditions, created_at, updated_at
		FROM plant_species ORDER BY scientific_name`)
	if err != nil {
		return nil, fmt.Errorf("list species: %w", err)
	}
	defer rows.Close()

	var result []*plant.PlantSpecies
	for rows.Next() {
		s, err := scanSpecies(rows.Scan)
		if err != nil {
			return nil, err
		}
		result = append(result, s)
	}
	return result, rows.Err()
}

func (r *PostgresSpeciesRepository) Update(ctx context.Context, s *plant.PlantSpecies) error {
	_, err := r.db.pool.Exec(ctx, `
		UPDATE plant_species SET scientific_name=$2, common_names=$3, care_instructions=$4, optimal_conditions=$5, updated_at=$6
		WHERE id=$1`,
		s.ID, s.ScientificName, s.CommonNames,
		marshalJSON(s.CareInstructions), marshalJSON(s.OptimalConditions), time.Now(),
	)
	if err != nil {
		return fmt.Errorf("update species: %w", err)
	}
	return nil
}

func scanSpecies(scan func(dest ...any) error) (*plant.PlantSpecies, error) {
	var s plant.PlantSpecies
	var careJSON, condJSON []byte

	err := scan(&s.ID, &s.ScientificName, &s.CommonNames, &careJSON, &condJSON, &s.CreatedAt, &s.UpdatedAt)
	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, nil
		}
		return nil, fmt.Errorf("scan species: %w", err)
	}

	if err := unmarshalJSON(careJSON, &s.CareInstructions); err != nil {
		return nil, fmt.Errorf("unmarshal care instructions: %w", err)
	}
	if err := unmarshalJSON(condJSON, &s.OptimalConditions); err != nil {
		return nil, fmt.Errorf("unmarshal optimal conditions: %w", err)
	}
	return &s, nil
}
