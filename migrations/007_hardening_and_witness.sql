-- Phase 12 Hardening: Independent rainfall stations/observations, device reputation,
-- water quality evidence, external witness checkpoints, and credit disputes.

CREATE TABLE IF NOT EXISTS rain_gauge_stations (
    id text PRIMARY KEY,
    name text NOT NULL,
    h3_index text NOT NULL,
    latitude double precision NOT NULL,
    longitude double precision NOT NULL,
    calibration_version text NOT NULL DEFAULT 'v1',
    uncertainty_mm double precision NOT NULL DEFAULT 0.5,
    health text NOT NULL DEFAULT 'HEALTHY',
    registered_at timestamptz NOT NULL DEFAULT now()
);

CREATE TABLE IF NOT EXISTS device_reputation (
    device_id text PRIMARY KEY REFERENCES device(id) ON DELETE CASCADE,
    organisation_id uuid REFERENCES organisations(id),
    model_version text NOT NULL DEFAULT 'rep-v1.0',
    score double precision NOT NULL DEFAULT 0.75 CHECK (score >= 0 AND score <= 1),
    accepted_count integer NOT NULL DEFAULT 0,
    quarantined_count integer NOT NULL DEFAULT 0,
    ground_truth_false_count integer NOT NULL DEFAULT 0,
    replay_attempts integer NOT NULL DEFAULT 0,
    invalid_signatures integer NOT NULL DEFAULT 0,
    missing_count integer NOT NULL DEFAULT 0,
    appeals_succeeded integer NOT NULL DEFAULT 0,
    updated_at timestamptz NOT NULL DEFAULT now()
);

CREATE TABLE IF NOT EXISTS water_quality_readings (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    building_id uuid NOT NULL REFERENCES building(id),
    source_id uuid REFERENCES water_sources(id),
    ph double precision NOT NULL,
    turbidity_ntu double precision NOT NULL CHECK (turbidity_ntu >= 0),
    conductivity_us double precision NOT NULL CHECK (conductivity_us >= 0),
    temperature_c double precision NOT NULL,
    evidence_level text NOT NULL CHECK (evidence_level IN ('SENSOR_SCREENED', 'LAB_CONFIRMED')),
    classification text NOT NULL CHECK (classification IN ('POTABLE', 'NON_POTABLE_RWH', 'TREATED_GREYWATER', 'RESTRICTED')),
    lab_cert_ref text NOT NULL DEFAULT '',
    observed_at timestamptz NOT NULL,
    created_at timestamptz NOT NULL DEFAULT now()
);

CREATE INDEX IF NOT EXISTS wq_building_time_idx ON water_quality_readings (building_id, observed_at DESC);

CREATE TABLE IF NOT EXISTS witness_checkpoints (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    schema text NOT NULL,
    seq bigint NOT NULL,
    head_hash char(64) NOT NULL,
    key_id text NOT NULL,
    signature_hex text NOT NULL,
    witness_ref text NOT NULL,
    checkpoint_time timestamptz NOT NULL,
    created_at timestamptz NOT NULL DEFAULT now()
);
