-- Phase 1 (cont.): Building water accounting, reconciliation, evidence provenance,
-- sensor health & maintenance, urban digital twin simulation, and city H3 aggregates.

CREATE TABLE IF NOT EXISTS water_accounts (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    building_id uuid NOT NULL REFERENCES building(id),
    organisation_id uuid REFERENCES organisations(id),
    period_type text NOT NULL CHECK (period_type IN ('hourly', 'daily', 'monthly')),
    period_start timestamptz NOT NULL,
    period_end timestamptz NOT NULL,
    opening_storage_litres numeric(14,4) NOT NULL DEFAULT 0,
    municipal_inflow_litres numeric(14,4) NOT NULL DEFAULT 0,
    borewell_inflow_litres numeric(14,4) NOT NULL DEFAULT 0,
    tanker_inflow_litres numeric(14,4) NOT NULL DEFAULT 0,
    rainwater_inflow_litres numeric(14,4) NOT NULL DEFAULT 0,
    total_inflow_litres numeric(14,4) NOT NULL DEFAULT 0,
    consumption_litres numeric(14,4) NOT NULL DEFAULT 0,
    known_outflow_litres numeric(14,4) NOT NULL DEFAULT 0,
    measured_overflow_litres numeric(14,4) NOT NULL DEFAULT 0,
    confirmed_loss_litres numeric(14,4) NOT NULL DEFAULT 0,
    closing_storage_litres numeric(14,4) NOT NULL DEFAULT 0,
    unexplained_diff_litres numeric(14,4) NOT NULL DEFAULT 0,
    status text NOT NULL CHECK (status IN ('COMPLETE', 'PARTIAL', 'REVIEW_REQUIRED', 'INSUFFICIENT_EVIDENCE')),
    data_completeness numeric(5,4) NOT NULL DEFAULT 0 CHECK (data_completeness >= 0 AND data_completeness <= 1),
    uncertainty_litres numeric(14,4) NOT NULL DEFAULT 0,
    is_simulated boolean NOT NULL DEFAULT false,
    notes text NOT NULL DEFAULT '',
    computed_at timestamptz NOT NULL DEFAULT now(),
    UNIQUE (building_id, period_type, period_start)
);

CREATE INDEX IF NOT EXISTS water_accounts_bldg_period_idx ON water_accounts (building_id, period_type, period_start DESC);

CREATE TABLE IF NOT EXISTS water_account_entries (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    water_account_id uuid NOT NULL REFERENCES water_accounts(id) ON DELETE CASCADE,
    entry_kind text NOT NULL CHECK (entry_kind IN (
        'opening_storage', 'inflow', 'consumption', 'known_outflow', 'overflow', 'confirmed_loss', 'closing_storage', 'unexplained_diff'
    )),
    source_type text NOT NULL DEFAULT '',
    measurement_boundary text NOT NULL DEFAULT '',
    volume_litres numeric(14,4) NOT NULL,
    source_measurement_id uuid REFERENCES source_measurements(id),
    notes text NOT NULL DEFAULT '',
    created_at timestamptz NOT NULL DEFAULT now()
);

CREATE TABLE IF NOT EXISTS reconciliation_results (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    water_account_id uuid NOT NULL REFERENCES water_accounts(id) ON DELETE CASCADE,
    building_id uuid NOT NULL REFERENCES building(id),
    status text NOT NULL CHECK (status IN ('COMPLETE', 'PARTIAL', 'REVIEW_REQUIRED', 'INSUFFICIENT_EVIDENCE')),
    discrepancy_litres numeric(14,4) NOT NULL DEFAULT 0,
    discrepancy_ratio double precision NOT NULL DEFAULT 0,
    findings jsonb NOT NULL DEFAULT '[]'::jsonb,
    created_at timestamptz NOT NULL DEFAULT now()
);

CREATE TABLE IF NOT EXISTS evidence_records (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    organisation_id uuid REFERENCES organisations(id),
    building_id uuid REFERENCES building(id),
    entity_type text NOT NULL,
    entity_id text NOT NULL,
    source_type text NOT NULL DEFAULT '',
    device_id text REFERENCES device(id),
    meter_id uuid REFERENCES meters(id),
    observed_at timestamptz NOT NULL,
    unit text NOT NULL DEFAULT 'litres',
    measurement_boundary text NOT NULL DEFAULT '',
    calibration_version text NOT NULL DEFAULT 'v1',
    verification_decision text NOT NULL CHECK (verification_decision IN ('ACCEPT', 'PROVISIONAL_ESCROW', 'QUARANTINE')),
    reason_codes jsonb NOT NULL DEFAULT '[]'::jsonb,
    reference_evidence jsonb NOT NULL DEFAULT '{}'::jsonb,
    confidence_metadata jsonb NOT NULL DEFAULT '{}'::jsonb,
    ledger_seq bigint,
    created_at timestamptz NOT NULL DEFAULT now()
);

CREATE INDEX IF NOT EXISTS evidence_records_bldg_idx ON evidence_records (building_id, observed_at DESC);
CREATE INDEX IF NOT EXISTS evidence_records_entity_idx ON evidence_records (entity_type, entity_id);

CREATE TABLE IF NOT EXISTS device_health (
    device_id text PRIMARY KEY REFERENCES device(id) ON DELETE CASCADE,
    building_id uuid NOT NULL REFERENCES building(id),
    health_status text NOT NULL DEFAULT 'UNKNOWN' CHECK (health_status IN (
        'HEALTHY', 'DEGRADED', 'OFFLINE', 'CALIBRATION_REQUIRED', 'REVOKED', 'UNKNOWN'
    )),
    last_seen_at timestamptz,
    battery_pct double precision CHECK (battery_pct IS NULL OR (battery_pct >= 0 AND battery_pct <= 100)),
    drift_score double precision,
    missing_reading_count integer NOT NULL DEFAULT 0,
    invalid_signature_count integer NOT NULL DEFAULT 0,
    calibration_due_at timestamptz,
    notes text NOT NULL DEFAULT '',
    updated_at timestamptz NOT NULL DEFAULT now()
);

CREATE TABLE IF NOT EXISTS maintenance_records (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    organisation_id uuid REFERENCES organisations(id),
    building_id uuid NOT NULL REFERENCES building(id),
    device_id text REFERENCES device(id),
    tank_id uuid REFERENCES tanks(id),
    record_type text NOT NULL CHECK (record_type IN ('calibration', 'cleaning', 'repair', 'inspection', 'battery_replacement', 'sensor_replacement')),
    description text NOT NULL DEFAULT '',
    performed_by text NOT NULL DEFAULT '',
    performed_at timestamptz NOT NULL DEFAULT now(),
    next_due_at timestamptz,
    created_at timestamptz NOT NULL DEFAULT now()
);

CREATE TABLE IF NOT EXISTS simulation_scenarios (
    id text PRIMARY KEY,
    name text NOT NULL,
    description text NOT NULL DEFAULT '',
    category text NOT NULL DEFAULT 'operational',
    config jsonb NOT NULL DEFAULT '{}'::jsonb,
    created_at timestamptz NOT NULL DEFAULT now()
);

CREATE TABLE IF NOT EXISTS simulation_runs (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    scenario_id text NOT NULL REFERENCES simulation_scenarios(id),
    seed bigint NOT NULL,
    speed_factor double precision NOT NULL DEFAULT 1.0,
    status text NOT NULL DEFAULT 'CREATED' CHECK (status IN ('CREATED', 'RUNNING', 'PAUSED', 'STOPPED', 'COMPLETED', 'FAILED')),
    sim_clock_start timestamptz NOT NULL,
    sim_clock_current timestamptz NOT NULL,
    started_at timestamptz,
    ended_at timestamptz,
    config jsonb NOT NULL DEFAULT '{}'::jsonb,
    created_at timestamptz NOT NULL DEFAULT now()
);

CREATE TABLE IF NOT EXISTS simulation_events (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    run_id uuid NOT NULL REFERENCES simulation_runs(id) ON DELETE CASCADE,
    sim_time timestamptz NOT NULL,
    building_id text NOT NULL,
    event_type text NOT NULL,
    payload jsonb NOT NULL DEFAULT '{}'::jsonb,
    created_at timestamptz NOT NULL DEFAULT now()
);

CREATE INDEX IF NOT EXISTS simulation_events_run_time_idx ON simulation_events (run_id, sim_time);

-- Ground truth is strictly isolated from production telemetry verification APIs.
CREATE TABLE IF NOT EXISTS simulation_ground_truth (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    run_id uuid NOT NULL REFERENCES simulation_runs(id) ON DELETE CASCADE,
    sim_time timestamptz NOT NULL,
    building_id text NOT NULL,
    actual_municipal_litres numeric(14,4) NOT NULL DEFAULT 0,
    actual_borewell_litres numeric(14,4) NOT NULL DEFAULT 0,
    actual_tanker_litres numeric(14,4) NOT NULL DEFAULT 0,
    actual_rainwater_litres numeric(14,4) NOT NULL DEFAULT 0,
    actual_tank_level_litres numeric(14,4) NOT NULL DEFAULT 0,
    actual_consumption_litres numeric(14,4) NOT NULL DEFAULT 0,
    actual_rainfall_mm numeric(10,4) NOT NULL DEFAULT 0,
    expected_anomaly boolean NOT NULL DEFAULT false,
    expected_decision text NOT NULL DEFAULT 'ACCEPT',
    fault_label text NOT NULL DEFAULT '',
    created_at timestamptz NOT NULL DEFAULT now()
);

CREATE INDEX IF NOT EXISTS simulation_gt_run_time_idx ON simulation_ground_truth (run_id, sim_time);

CREATE TABLE IF NOT EXISTS simulation_evaluations (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    run_id uuid NOT NULL UNIQUE REFERENCES simulation_runs(id) ON DELETE CASCADE,
    scenario_id text NOT NULL,
    true_positives integer NOT NULL DEFAULT 0,
    true_negatives integer NOT NULL DEFAULT 0,
    false_positives integer NOT NULL DEFAULT 0,
    false_negatives integer NOT NULL DEFAULT 0,
    precision_score double precision NOT NULL DEFAULT 0,
    recall_score double precision NOT NULL DEFAULT 0,
    f1_score double precision NOT NULL DEFAULT 0,
    false_acceptance_rate double precision NOT NULL DEFAULT 0,
    false_quarantine_rate double precision NOT NULL DEFAULT 0,
    mean_measurement_error_litres double precision NOT NULL DEFAULT 0,
    data_completeness double precision NOT NULL DEFAULT 0,
    avg_verification_latency_ms double precision NOT NULL DEFAULT 0,
    scenario_success_rate double precision NOT NULL DEFAULT 0,
    details jsonb NOT NULL DEFAULT '{}'::jsonb,
    evaluated_at timestamptz NOT NULL DEFAULT now()
);

CREATE TABLE IF NOT EXISTS city_aggregates (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    h3_index text NOT NULL,
    h3_resolution integer NOT NULL,
    period_start timestamptz NOT NULL,
    period_end timestamptz NOT NULL,
    registered_buildings integer NOT NULL DEFAULT 0,
    reporting_buildings integer NOT NULL DEFAULT 0,
    data_completeness double precision NOT NULL DEFAULT 0,
    municipal_litres numeric(14,4) NOT NULL DEFAULT 0,
    borewell_litres numeric(14,4) NOT NULL DEFAULT 0,
    tanker_litres numeric(14,4) NOT NULL DEFAULT 0,
    rainwater_litres numeric(14,4) NOT NULL DEFAULT 0,
    consumption_litres numeric(14,4) NOT NULL DEFAULT 0,
    unexplained_diff_litres numeric(14,4) NOT NULL DEFAULT 0,
    storage_risk_score double precision NOT NULL DEFAULT 0,
    rwh_performance_ratio double precision NOT NULL DEFAULT 0,
    healthy_devices integer NOT NULL DEFAULT 0,
    total_devices integer NOT NULL DEFAULT 0,
    computed_at timestamptz NOT NULL DEFAULT now(),
    UNIQUE (h3_index, h3_resolution, period_start)
);
