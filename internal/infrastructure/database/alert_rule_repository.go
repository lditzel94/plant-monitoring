package database

import (
	"context"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/lditzel94/plant-monitoring/internal/domain/alert"
)

type PostgresAlertRuleRepository struct {
	db *PostgresDB
}

func NewPostgresAlertRuleRepository(db *PostgresDB) *PostgresAlertRuleRepository {
	return &PostgresAlertRuleRepository{db: db}
}

func (r *PostgresAlertRuleRepository) Create(ctx context.Context, rule *alert.Rule) error {
	_, err := r.db.pool.Exec(ctx, `
		INSERT INTO alert_rules (id, plant_id, species_id, type, severity, condition, is_active, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)`,
		rule.ID, rule.PlantID, rule.SpeciesID,
		string(rule.Type), string(rule.Severity),
		marshalJSON(rule.Condition), rule.IsActive,
		rule.CreatedAt, rule.UpdatedAt,
	)
	if err != nil {
		return fmt.Errorf("insert alert rule: %w", err)
	}
	return nil
}

func (r *PostgresAlertRuleRepository) GetByID(ctx context.Context, id string) (*alert.Rule, error) {
	row := r.db.pool.QueryRow(ctx, `
		SELECT id::text, plant_id::text, species_id::text, type, severity, condition, is_active, created_at, updated_at
		FROM alert_rules WHERE id = $1`, id)
	return scanAlertRule(row.Scan)
}

func (r *PostgresAlertRuleRepository) GetActiveRules(ctx context.Context) ([]*alert.Rule, error) {
	rows, err := r.db.pool.Query(ctx, `
		SELECT id::text, plant_id::text, species_id::text, type, severity, condition, is_active, created_at, updated_at
		FROM alert_rules WHERE is_active = TRUE ORDER BY created_at`)
	if err != nil {
		return nil, fmt.Errorf("get active alert rules: %w", err)
	}
	defer rows.Close()

	var rules []*alert.Rule
	for rows.Next() {
		rule, err := scanAlertRule(rows.Scan)
		if err != nil {
			return nil, err
		}
		rules = append(rules, rule)
	}
	return rules, rows.Err()
}

func (r *PostgresAlertRuleRepository) GetByPlantID(ctx context.Context, plantID string) ([]*alert.Rule, error) {
	rows, err := r.db.pool.Query(ctx, `
		SELECT id::text, plant_id::text, species_id::text, type, severity, condition, is_active, created_at, updated_at
		FROM alert_rules WHERE plant_id = $1 ORDER BY created_at`, plantID)
	if err != nil {
		return nil, fmt.Errorf("get alert rules by plant: %w", err)
	}
	defer rows.Close()

	var rules []*alert.Rule
	for rows.Next() {
		rule, err := scanAlertRule(rows.Scan)
		if err != nil {
			return nil, err
		}
		rules = append(rules, rule)
	}
	return rules, rows.Err()
}

func (r *PostgresAlertRuleRepository) Update(ctx context.Context, rule *alert.Rule) error {
	_, err := r.db.pool.Exec(ctx, `
		UPDATE alert_rules SET plant_id=$2, species_id=$3, type=$4, severity=$5, condition=$6, is_active=$7, updated_at=$8
		WHERE id=$1`,
		rule.ID, rule.PlantID, rule.SpeciesID,
		string(rule.Type), string(rule.Severity),
		marshalJSON(rule.Condition), rule.IsActive, time.Now(),
	)
	if err != nil {
		return fmt.Errorf("update alert rule: %w", err)
	}
	return nil
}

func (r *PostgresAlertRuleRepository) Delete(ctx context.Context, id string) error {
	_, err := r.db.pool.Exec(ctx, `DELETE FROM alert_rules WHERE id = $1`, id)
	if err != nil {
		return fmt.Errorf("delete alert rule: %w", err)
	}
	return nil
}

func scanAlertRule(scan func(dest ...any) error) (*alert.Rule, error) {
	var rule alert.Rule
	var ruleType, severity string
	var plantID, speciesID *string
	var condJSON []byte

	err := scan(
		&rule.ID, &plantID, &speciesID,
		&ruleType, &severity, &condJSON, &rule.IsActive,
		&rule.CreatedAt, &rule.UpdatedAt,
	)
	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, nil
		}
		return nil, fmt.Errorf("scan alert rule: %w", err)
	}

	rule.Type = alert.Type(ruleType)
	rule.Severity = alert.Severity(severity)
	rule.PlantID = plantID
	rule.SpeciesID = speciesID
	if err := unmarshalJSON(condJSON, &rule.Condition); err != nil {
		return nil, fmt.Errorf("unmarshal alert rule condition: %w", err)
	}
	return &rule, nil
}
