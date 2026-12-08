CREATE TABLE IF NOT EXISTS water_metric_definitions (
    metric_id text PRIMARY KEY,
    domain text NOT NULL,
    formula text NOT NULL,
    unit text NOT NULL,
    missing_data_policy text NOT NULL,
    calculation_version text NOT NULL DEFAULT 'metrics-v1.0',
    created_at timestamptz NOT NULL DEFAULT now()
);

CREATE TABLE IF NOT EXISTS water_metric_observations (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    metric_id text NOT NULL REFERENCES water_metric_definitions(metric_id),
    building_id uuid REFERENCES building(id),
    period text NOT NULL,
    value double precision,
    unit text NOT NULL,
    data_class text NOT NULL CHECK (data_class IN (
        'MEASURED', 'VERIFIED', 'ESTIMATED', 'FORECAST', 'SIMULATED', 'UNVERIFIED', 'STALE', 'UNAVAILABLE'
    )),
    confidence double precision NOT NULL DEFAULT 0 CHECK (confidence >= 0 AND confidence <= 1),
    uncertainty double precision,
    calculation_version text NOT NULL DEFAULT 'metrics-v1.0',
    provenance jsonb NOT NULL DEFAULT '{}'::jsonb,
    computed_at timestamptz NOT NULL DEFAULT now()
);

CREATE INDEX IF NOT EXISTS metric_obs_bldg_time_idx ON water_metric_observations (building_id, computed_at DESC);

CREATE TABLE IF NOT EXISTS ml_model_registry (
    model_id text PRIMARY KEY,
    model_name text NOT NULL,
    version text NOT NULL,
    feature_version text NOT NULL,
    status text NOT NULL CHECK (status IN ('ACTIVE', 'SHADOW', 'DEPRECATED', 'ROLLBACK')),
    drift_status text NOT NULL DEFAULT 'NOMINAL' CHECK (drift_status IN ('NOMINAL', 'DRIFT_WARNING', 'RETRAIN_REQUIRED')),
    advisory_only boolean NOT NULL DEFAULT true,
    created_at timestamptz NOT NULL DEFAULT now()
);

CREATE TABLE IF NOT EXISTS ml_model_evaluations (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    model_id text NOT NULL REFERENCES ml_model_registry(model_id),
    dataset_ref text NOT NULL,
    metrics jsonb NOT NULL,
    evaluated_at timestamptz NOT NULL DEFAULT now()
);

CREATE TABLE IF NOT EXISTS ml_forecasts (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    model_id text NOT NULL REFERENCES ml_model_registry(model_id),
    building_id uuid REFERENCES building(id),
    horizon text NOT NULL,
    predicted_value double precision,
    lower_bound double precision,
    upper_bound double precision,
    unit text NOT NULL,
    data_class text NOT NULL DEFAULT 'FORECAST',
    explanation text NOT NULL DEFAULT '',
    created_at timestamptz NOT NULL DEFAULT now()
);

CREATE TABLE IF NOT EXISTS ml_anomaly_events (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    model_id text NOT NULL REFERENCES ml_model_registry(model_id),
    building_id uuid REFERENCES building(id),
    anomaly_type text NOT NULL,
    score double precision NOT NULL,
    flagged boolean NOT NULL,
    advisory_only boolean NOT NULL DEFAULT true,
    explanation text NOT NULL DEFAULT '',
    detected_at timestamptz NOT NULL DEFAULT now()
);
