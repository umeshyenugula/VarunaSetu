-- Phase 1: Organisations, RBAC memberships, extended building registry,
-- water sources, meters, calibrations, tanks, and source measurements.
-- Additive to 001_service.sql, 002_ledger.sql, and 003_audit_event_ref_idx.sql.

CREATE TABLE IF NOT EXISTS organisations (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    name text NOT NULL,
    slug text NOT NULL UNIQUE,
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now()
);

CREATE TABLE IF NOT EXISTS memberships (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    organisation_id uuid NOT NULL REFERENCES organisations(id) ON DELETE CASCADE,
    user_id text NOT NULL,
    email text,
    role text NOT NULL CHECK (role IN (
        'platform_admin',
        'org_admin',
        'building_manager',
        'device_operator',
        'auditor',
        'read_only_authority'
    )),
    api_key_hash char(64),
    active boolean NOT NULL DEFAULT true,
    created_at timestamptz NOT NULL DEFAULT now(),
    UNIQUE (organisation_id, user_id)
);

CREATE INDEX IF NOT EXISTS memberships_org_idx ON memberships (organisation_id);
CREATE INDEX IF NOT EXISTS memberships_apikey_idx ON memberships (api_key_hash) WHERE api_key_hash IS NOT NULL;

-- Extend existing building table additively so legacy queries and citysim continue working.
ALTER TABLE building ADD COLUMN IF NOT EXISTS organisation_id uuid REFERENCES organisations(id);
ALTER TABLE building ADD COLUMN IF NOT EXISTS name text NOT NULL DEFAULT '';
ALTER TABLE building ADD COLUMN IF NOT EXISTS category text NOT NULL DEFAULT 'other'
    CHECK (category IN (
        'residential_apartment',
        'individual_residential',
        'commercial',
        'educational',
        'industrial',
        'government',
        'other'
    ));
ALTER TABLE building ADD COLUMN IF NOT EXISTS address text NOT NULL DEFAULT '';
ALTER TABLE building ADD COLUMN IF NOT EXISTS h3_index text NOT NULL DEFAULT '';
ALTER TABLE building ADD COLUMN IF NOT EXISTS roof_area_m2 double precision CHECK (roof_area_m2 IS NULL OR roof_area_m2 >= 0);
ALTER TABLE building ADD COLUMN IF NOT EXISTS roof_surface_type text NOT NULL DEFAULT '';
ALTER TABLE building ADD COLUMN IF NOT EXISTS runoff_coeff double precision CHECK (runoff_coeff IS NULL OR (runoff_coeff > 0 AND runoff_coeff <= 1));
ALTER TABLE building ADD COLUMN IF NOT EXISTS units_count integer CHECK (units_count IS NULL OR units_count >= 0);
ALTER TABLE building ADD COLUMN IF NOT EXISTS occupancy_count integer CHECK (occupancy_count IS NULL OR occupancy_count >= 0);
ALTER TABLE building ADD COLUMN IF NOT EXISTS archived_at timestamptz;

CREATE INDEX IF NOT EXISTS building_org_idx ON building (organisation_id) WHERE archived_at IS NULL;
CREATE INDEX IF NOT EXISTS building_h3_idx ON building (h3_index) WHERE h3_index <> '';
CREATE INDEX IF NOT EXISTS building_location_gist_idx ON building USING gist (location);

CREATE TABLE IF NOT EXISTS building_metadata (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    building_id uuid NOT NULL REFERENCES building(id) ON DELETE CASCADE,
    meta_key text NOT NULL,
    meta_value jsonb NOT NULL DEFAULT '{}'::jsonb,
    restricted boolean NOT NULL DEFAULT false,
    updated_at timestamptz NOT NULL DEFAULT now(),
    UNIQUE (building_id, meta_key)
);

CREATE TABLE IF NOT EXISTS water_sources (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    building_id uuid NOT NULL REFERENCES building(id),
    organisation_id uuid REFERENCES organisations(id),
    source_type text NOT NULL CHECK (source_type IN ('municipal', 'borewell', 'tanker', 'rainwater')),
    name text NOT NULL,
    external_ref text NOT NULL DEFAULT '',
    measurement_boundary text NOT NULL DEFAULT 'building_inlet',
    supply_schedule jsonb NOT NULL DEFAULT '{}'::jsonb,
    metadata jsonb NOT NULL DEFAULT '{}'::jsonb,
    active boolean NOT NULL DEFAULT true,
    archived_at timestamptz,
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now()
);

CREATE INDEX IF NOT EXISTS water_sources_building_idx ON water_sources (building_id, source_type);

CREATE TABLE IF NOT EXISTS tanks (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    building_id uuid NOT NULL REFERENCES building(id),
    organisation_id uuid REFERENCES organisations(id),
    name text NOT NULL,
    category text NOT NULL CHECK (category IN ('underground', 'overhead', 'rainwater', 'other')),
    geometry_type text NOT NULL CHECK (geometry_type IN ('rectangular', 'cylindrical_vertical', 'cylindrical_horizontal', 'custom_table')),
    capacity_litres numeric(14,4) NOT NULL CHECK (capacity_litres > 0),
    length_m double precision,
    width_m double precision,
    height_m double precision,
    radius_m double precision,
    calibration_table jsonb NOT NULL DEFAULT '[]'::jsonb,
    sensor_device_id text REFERENCES device(id),
    active boolean NOT NULL DEFAULT true,
    archived_at timestamptz,
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now()
);

CREATE INDEX IF NOT EXISTS tanks_building_idx ON tanks (building_id) WHERE archived_at IS NULL;

CREATE TABLE IF NOT EXISTS tank_geometry (
    tank_id uuid PRIMARY KEY REFERENCES tanks(id) ON DELETE CASCADE,
    geometry_type text NOT NULL,
    dimensions jsonb NOT NULL DEFAULT '{}'::jsonb,
    calibration_points jsonb NOT NULL DEFAULT '[]'::jsonb,
    updated_at timestamptz NOT NULL DEFAULT now()
);

CREATE TABLE IF NOT EXISTS meters (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    building_id uuid NOT NULL REFERENCES building(id),
    organisation_id uuid REFERENCES organisations(id),
    water_source_id uuid REFERENCES water_sources(id),
    tank_id uuid REFERENCES tanks(id),
    device_id text REFERENCES device(id),
    meter_type text NOT NULL CHECK (meter_type IN ('municipal_inlet', 'borewell_extraction', 'tanker_receiving', 'rwh_collection', 'rwh_overflow', 'recharge_inlet', 'tank_level', 'consumption', 'transfer')),
    serial_number text NOT NULL DEFAULT '',
    unit text NOT NULL DEFAULT 'litres',
    measurement_boundary text NOT NULL DEFAULT 'inlet',
    calibration_version text NOT NULL DEFAULT 'v1',
    installed_at timestamptz NOT NULL DEFAULT now(),
    archived_at timestamptz,
    created_at timestamptz NOT NULL DEFAULT now()
);

CREATE INDEX IF NOT EXISTS meters_building_idx ON meters (building_id);
CREATE INDEX IF NOT EXISTS meters_device_idx ON meters (device_id) WHERE device_id IS NOT NULL;

CREATE TABLE IF NOT EXISTS meter_calibrations (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    meter_id uuid NOT NULL REFERENCES meters(id) ON DELETE CASCADE,
    version text NOT NULL,
    factor double precision NOT NULL DEFAULT 1.0 CHECK (factor > 0),
    offset_value double precision NOT NULL DEFAULT 0.0,
    valid_from timestamptz NOT NULL DEFAULT now(),
    valid_until timestamptz,
    calibrated_by text NOT NULL DEFAULT '',
    notes text NOT NULL DEFAULT '',
    created_at timestamptz NOT NULL DEFAULT now(),
    UNIQUE (meter_id, version)
);

CREATE TABLE IF NOT EXISTS source_measurements (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    building_id uuid NOT NULL REFERENCES building(id),
    organisation_id uuid REFERENCES organisations(id),
    water_source_id uuid NOT NULL REFERENCES water_sources(id),
    meter_id uuid REFERENCES meters(id),
    device_id text REFERENCES device(id),
    source_type text NOT NULL CHECK (source_type IN ('municipal', 'borewell', 'tanker', 'rainwater')),
    reading_type text NOT NULL DEFAULT 'interval_volume',
    cumulative_value numeric(14,4),
    volume_litres numeric(14,4) NOT NULL CHECK (volume_litres >= 0),
    unit text NOT NULL DEFAULT 'litres',
    measurement_boundary text NOT NULL DEFAULT 'building_inlet',
    reading_time timestamptz NOT NULL,
    received_at timestamptz NOT NULL DEFAULT now(),
    evidence_source text NOT NULL DEFAULT 'meter',
    verification_state text NOT NULL DEFAULT 'ACCEPT' CHECK (verification_state IN ('ACCEPT', 'PROVISIONAL_ESCROW', 'QUARANTINE')),
    verification_reason text NOT NULL DEFAULT '',
    confidence_score double precision NOT NULL DEFAULT 1.0 CHECK (confidence_score >= 0 AND confidence_score <= 1),
    is_simulated boolean NOT NULL DEFAULT false,
    metadata jsonb NOT NULL DEFAULT '{}'::jsonb
);

CREATE INDEX IF NOT EXISTS source_measurements_bldg_time_idx ON source_measurements (building_id, reading_time DESC);
CREATE INDEX IF NOT EXISTS source_measurements_source_time_idx ON source_measurements (water_source_id, reading_time DESC);

CREATE TABLE IF NOT EXISTS tanker_deliveries (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    building_id uuid NOT NULL REFERENCES building(id),
    organisation_id uuid REFERENCES organisations(id),
    water_source_id uuid NOT NULL REFERENCES water_sources(id),
    delivery_ref text NOT NULL,
    supplier_ref text NOT NULL DEFAULT '',
    delivery_time timestamptz NOT NULL,
    claimed_litres numeric(14,4) NOT NULL CHECK (claimed_litres >= 0),
    measured_litres numeric(14,4) CHECK (measured_litres IS NULL OR measured_litres >= 0),
    tank_delta_litres numeric(14,4),
    receipt_ref text NOT NULL DEFAULT '',
    discrepancy_litres numeric(14,4) NOT NULL DEFAULT 0,
    discrepancy_status text NOT NULL DEFAULT 'UNVERIFIED' CHECK (discrepancy_status IN ('MATCHED', 'DISCREPANCY_DETECTED', 'UNVERIFIED', 'PENDING_EVIDENCE')),
    verification_state text NOT NULL DEFAULT 'PROVISIONAL_ESCROW' CHECK (verification_state IN ('ACCEPT', 'PROVISIONAL_ESCROW', 'QUARANTINE')),
    is_simulated boolean NOT NULL DEFAULT false,
    notes text NOT NULL DEFAULT '',
    created_at timestamptz NOT NULL DEFAULT now(),
    UNIQUE (building_id, delivery_ref)
);

CREATE INDEX IF NOT EXISTS tanker_deliveries_bldg_time_idx ON tanker_deliveries (building_id, delivery_time DESC);

CREATE TABLE IF NOT EXISTS tank_level_readings (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    tank_id uuid NOT NULL REFERENCES tanks(id),
    building_id uuid NOT NULL REFERENCES building(id),
    device_id text REFERENCES device(id),
    level_m double precision NOT NULL CHECK (level_m >= 0),
    volume_litres numeric(14,4) NOT NULL CHECK (volume_litres >= 0),
    overflow_litres numeric(14,4) NOT NULL DEFAULT 0 CHECK (overflow_litres >= 0),
    reading_time timestamptz NOT NULL,
    verification_state text NOT NULL DEFAULT 'ACCEPT' CHECK (verification_state IN ('ACCEPT', 'PROVISIONAL_ESCROW', 'QUARANTINE')),
    calibration_version text NOT NULL DEFAULT 'v1',
    is_simulated boolean NOT NULL DEFAULT false,
    created_at timestamptz NOT NULL DEFAULT now()
);

CREATE INDEX IF NOT EXISTS tank_level_readings_tank_time_idx ON tank_level_readings (tank_id, reading_time DESC);

CREATE TABLE IF NOT EXISTS consumption_points (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    building_id uuid NOT NULL REFERENCES building(id),
    name text NOT NULL,
    category text NOT NULL DEFAULT 'domestic',
    meter_id uuid REFERENCES meters(id),
    active boolean NOT NULL DEFAULT true,
    created_at timestamptz NOT NULL DEFAULT now()
);

CREATE TABLE IF NOT EXISTS consumption_readings (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    consumption_point_id uuid REFERENCES consumption_points(id),
    building_id uuid NOT NULL REFERENCES building(id),
    meter_id uuid REFERENCES meters(id),
    volume_litres numeric(14,4) NOT NULL CHECK (volume_litres >= 0),
    known_outflow_litres numeric(14,4) NOT NULL DEFAULT 0 CHECK (known_outflow_litres >= 0),
    confirmed_loss_litres numeric(14,4) NOT NULL DEFAULT 0 CHECK (confirmed_loss_litres >= 0),
    reading_time timestamptz NOT NULL,
    measurement_boundary text NOT NULL DEFAULT 'building_consumption',
    verification_state text NOT NULL DEFAULT 'ACCEPT' CHECK (verification_state IN ('ACCEPT', 'PROVISIONAL_ESCROW', 'QUARANTINE')),
    is_simulated boolean NOT NULL DEFAULT false,
    created_at timestamptz NOT NULL DEFAULT now()
);

CREATE INDEX IF NOT EXISTS consumption_readings_bldg_time_idx ON consumption_readings (building_id, reading_time DESC);

CREATE TABLE IF NOT EXISTS rainfall_observations (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    building_id uuid REFERENCES building(id),
    h3_index text NOT NULL,
    device_id text REFERENCES device(id),
    source_type text NOT NULL DEFAULT 'gauge' CHECK (source_type IN ('gauge', 'radar', 'satellite', 'simulated')),
    rainfall_mm numeric(10,4) NOT NULL CHECK (rainfall_mm >= 0),
    observed_at timestamptz NOT NULL,
    confidence double precision NOT NULL DEFAULT 1.0,
    metadata jsonb NOT NULL DEFAULT '{}'::jsonb,
    created_at timestamptz NOT NULL DEFAULT now()
);

CREATE INDEX IF NOT EXISTS rainfall_obs_h3_time_idx ON rainfall_observations (h3_index, observed_at DESC);

CREATE TABLE IF NOT EXISTS rainwater_harvesting_assets (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    building_id uuid NOT NULL UNIQUE REFERENCES building(id),
    roof_area_m2 double precision NOT NULL CHECK (roof_area_m2 > 0),
    roof_surface_type text NOT NULL DEFAULT 'concrete',
    runoff_coeff double precision NOT NULL CHECK (runoff_coeff > 0 AND runoff_coeff <= 1),
    collection_meter_id uuid REFERENCES meters(id),
    storage_tank_id uuid REFERENCES tanks(id),
    recharge_pit_meter_id uuid REFERENCES meters(id),
    overflow_meter_id uuid REFERENCES meters(id),
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now()
);
