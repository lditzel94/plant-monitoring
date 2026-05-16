-- Drop triggers
DROP TRIGGER IF EXISTS update_alerts_updated_at ON alerts;
DROP TRIGGER IF EXISTS update_alert_rules_updated_at ON alert_rules;
DROP TRIGGER IF EXISTS update_care_schedules_updated_at ON care_schedules;
DROP TRIGGER IF EXISTS update_sensors_updated_at ON sensors;
DROP TRIGGER IF EXISTS update_plants_updated_at ON plants;
DROP TRIGGER IF EXISTS update_plant_species_updated_at ON plant_species;

-- Drop function
DROP FUNCTION IF EXISTS update_updated_at_column();

-- Drop tables in reverse order
DROP TABLE IF EXISTS health_assessments;
DROP TABLE IF EXISTS alerts;
DROP TABLE IF EXISTS alert_rules;
DROP TABLE IF EXISTS care_schedules;
DROP TABLE IF EXISTS care_events;
DROP TABLE IF EXISTS sensor_readings;
DROP TABLE IF EXISTS sensors;
DROP TABLE IF EXISTS plants;
DROP TABLE IF EXISTS plant_species;

-- Drop extension
DROP EXTENSION IF EXISTS "uuid-ossp";

