-- Enable UUID extension
CREATE EXTENSION IF NOT EXISTS "uuid-ossp";

-- Plant species table
CREATE TABLE IF NOT EXISTS plant_species (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    scientific_name VARCHAR(255) NOT NULL UNIQUE,
    common_names TEXT[] NOT NULL DEFAULT '{}',
    care_instructions JSONB,
    optimal_conditions JSONB,
    created_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW()
);

-- Plants table
CREATE TABLE IF NOT EXISTS plants (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    species_id UUID NOT NULL REFERENCES plant_species(id) ON DELETE RESTRICT,
    name VARCHAR(255) NOT NULL,
    location VARCHAR(255),
    acquired_at TIMESTAMP WITH TIME ZONE NOT NULL,
    status VARCHAR(50) NOT NULL DEFAULT 'healthy',
    metadata JSONB,
    created_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_plants_species_id ON plants(species_id);
CREATE INDEX idx_plants_status ON plants(status);
CREATE INDEX idx_plants_location ON plants(location);

-- Sensors table
CREATE TABLE IF NOT EXISTS sensors (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    plant_id UUID NOT NULL REFERENCES plants(id) ON DELETE CASCADE,
    type VARCHAR(50) NOT NULL,
    device_id VARCHAR(255) NOT NULL UNIQUE,
    location VARCHAR(255),
    is_active BOOLEAN NOT NULL DEFAULT TRUE,
    last_reading_at TIMESTAMP WITH TIME ZONE,
    created_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_sensors_plant_id ON sensors(plant_id);
CREATE INDEX idx_sensors_device_id ON sensors(device_id);
CREATE INDEX idx_sensors_type ON sensors(type);

-- Sensor readings table (time-series optimized)
CREATE TABLE IF NOT EXISTS sensor_readings (
    id UUID DEFAULT uuid_generate_v4(),
    plant_id UUID NOT NULL REFERENCES plants(id) ON DELETE CASCADE,
    sensor_id UUID NOT NULL REFERENCES sensors(id) ON DELETE CASCADE,
    timestamp TIMESTAMP WITH TIME ZONE NOT NULL,
    temperature DOUBLE PRECISION,
    humidity DOUBLE PRECISION,
    light_level DOUBLE PRECISION,
    soil_moisture DOUBLE PRECISION,
    soil_ph DOUBLE PRECISION,
    metadata JSONB,
    PRIMARY KEY (timestamp, id)
);

-- Indexes for time-series queries
CREATE INDEX idx_sensor_readings_plant_id ON sensor_readings(plant_id, timestamp DESC);
CREATE INDEX idx_sensor_readings_sensor_id ON sensor_readings(sensor_id, timestamp DESC);
CREATE INDEX idx_sensor_readings_timestamp ON sensor_readings(timestamp DESC);

-- Convert to hypertable for TimescaleDB (if available)
-- SELECT create_hypertable('sensor_readings', 'timestamp', if_not_exists => TRUE);

-- Care events table
CREATE TABLE IF NOT EXISTS care_events (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    plant_id UUID NOT NULL REFERENCES plants(id) ON DELETE CASCADE,
    type VARCHAR(50) NOT NULL,
    performed_at TIMESTAMP WITH TIME ZONE NOT NULL,
    performed_by VARCHAR(255),
    notes TEXT,
    amount_value DOUBLE PRECISION,
    amount_unit VARCHAR(50),
    metadata JSONB,
    created_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_care_events_plant_id ON care_events(plant_id, performed_at DESC);
CREATE INDEX idx_care_events_type ON care_events(type);
CREATE INDEX idx_care_events_performed_at ON care_events(performed_at DESC);

-- Care schedules table
CREATE TABLE IF NOT EXISTS care_schedules (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    plant_id UUID NOT NULL REFERENCES plants(id) ON DELETE CASCADE,
    event_type VARCHAR(50) NOT NULL,
    frequency_interval INTEGER NOT NULL,
    frequency_unit VARCHAR(20) NOT NULL,
    amount_value DOUBLE PRECISION,
    amount_unit VARCHAR(50),
    is_active BOOLEAN NOT NULL DEFAULT TRUE,
    next_due_at TIMESTAMP WITH TIME ZONE,
    last_done_at TIMESTAMP WITH TIME ZONE,
    created_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_care_schedules_plant_id ON care_schedules(plant_id);
CREATE INDEX idx_care_schedules_next_due_at ON care_schedules(next_due_at) WHERE is_active = TRUE;

-- Alert rules table
CREATE TABLE IF NOT EXISTS alert_rules (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    plant_id UUID REFERENCES plants(id) ON DELETE CASCADE,
    species_id UUID REFERENCES plant_species(id) ON DELETE CASCADE,
    type VARCHAR(50) NOT NULL,
    severity VARCHAR(20) NOT NULL,
    condition JSONB NOT NULL,
    is_active BOOLEAN NOT NULL DEFAULT TRUE,
    created_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_alert_rules_plant_id ON alert_rules(plant_id) WHERE is_active = TRUE;
CREATE INDEX idx_alert_rules_species_id ON alert_rules(species_id) WHERE is_active = TRUE;

-- Alerts table
CREATE TABLE IF NOT EXISTS alerts (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    plant_id UUID NOT NULL REFERENCES plants(id) ON DELETE CASCADE,
    type VARCHAR(50) NOT NULL,
    severity VARCHAR(20) NOT NULL,
    title VARCHAR(255) NOT NULL,
    description TEXT NOT NULL,
    triggered_at TIMESTAMP WITH TIME ZONE NOT NULL,
    resolved_at TIMESTAMP WITH TIME ZONE,
    status VARCHAR(50) NOT NULL DEFAULT 'active',
    metadata JSONB,
    created_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_alerts_plant_id ON alerts(plant_id, triggered_at DESC);
CREATE INDEX idx_alerts_status ON alerts(status);
CREATE INDEX idx_alerts_severity ON alerts(severity);
CREATE INDEX idx_alerts_triggered_at ON alerts(triggered_at DESC);

-- Health assessments table
CREATE TABLE IF NOT EXISTS health_assessments (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    plant_id UUID NOT NULL REFERENCES plants(id) ON DELETE CASCADE,
    timestamp TIMESTAMP WITH TIME ZONE NOT NULL,
    overall_score DOUBLE PRECISION NOT NULL,
    status VARCHAR(50) NOT NULL,
    insights JSONB,
    recommendations JSONB,
    image_analysis JSONB,
    sensor_analysis JSONB,
    confidence DOUBLE PRECISION NOT NULL,
    model_version VARCHAR(100),
    created_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_health_assessments_plant_id ON health_assessments(plant_id, timestamp DESC);
CREATE INDEX idx_health_assessments_timestamp ON health_assessments(timestamp DESC);
CREATE INDEX idx_health_assessments_status ON health_assessments(status);

-- Function to update updated_at timestamp
CREATE OR REPLACE FUNCTION update_updated_at_column()
RETURNS TRIGGER AS $$
BEGIN
    NEW.updated_at = NOW();
    RETURN NEW;
END;
$$ language 'plpgsql';

-- Triggers for updated_at
CREATE TRIGGER update_plant_species_updated_at BEFORE UPDATE ON plant_species FOR EACH ROW EXECUTE FUNCTION update_updated_at_column();
CREATE TRIGGER update_plants_updated_at BEFORE UPDATE ON plants FOR EACH ROW EXECUTE FUNCTION update_updated_at_column();
CREATE TRIGGER update_sensors_updated_at BEFORE UPDATE ON sensors FOR EACH ROW EXECUTE FUNCTION update_updated_at_column();
CREATE TRIGGER update_care_schedules_updated_at BEFORE UPDATE ON care_schedules FOR EACH ROW EXECUTE FUNCTION update_updated_at_column();
CREATE TRIGGER update_alert_rules_updated_at BEFORE UPDATE ON alert_rules FOR EACH ROW EXECUTE FUNCTION update_updated_at_column();
CREATE TRIGGER update_alerts_updated_at BEFORE UPDATE ON alerts FOR EACH ROW EXECUTE FUNCTION update_updated_at_column();

