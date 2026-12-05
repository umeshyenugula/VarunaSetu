-- Phase 2 Expansion: Water Independence Score (WIS), Spatial-Graph Water Allocation,
-- Verifiable Water Credit Ledger (separate from audit_ledger_entry), and Rainwater Bank.

-- 1. Water Independence & Resilience Score (WIS)
CREATE TABLE IF NOT EXISTS water_independence_model_versions (
    version text PRIMARY KEY,
    weights jsonb NOT NULL,
    description text NOT NULL DEFAULT '',
    created_at timestamptz NOT NULL DEFAULT now()
);

CREATE TABLE IF NOT EXISTS water_independence_scores (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    building_id uuid NOT NULL REFERENCES building(id),
    organisation_id uuid REFERENCES organisations(id),
    ward_id text NOT NULL DEFAULT '',
    model_version text NOT NULL DEFAULT 'wis-v1.0',
    overall_score numeric(6,2) NOT NULL CHECK (overall_score >= 0 AND overall_score <= 100),
    status text NOT NULL CHECK (status IN ('COMPLETE', 'PARTIAL', 'INSUFFICIENT_DATA')),
    confidence_level numeric(5,4) NOT NULL CHECK (confidence_level >= 0 AND confidence_level <= 1),
    data_completeness numeric(5,4) NOT NULL CHECK (data_completeness >= 0 AND data_completeness <= 1),
    storage_resilience_days numeric(8,2) NOT NULL DEFAULT 0,
    groundwater_dependency_ratio numeric(5,4) NOT NULL DEFAULT 0,
    source_breakdown jsonb NOT NULL DEFAULT '{}'::jsonb,
    vulnerabilities jsonb NOT NULL DEFAULT '[]'::jsonb,
    interventions jsonb NOT NULL DEFAULT '[]'::jsonb,
    is_simulated boolean NOT NULL DEFAULT false,
    computed_at timestamptz NOT NULL DEFAULT now()
);

CREATE INDEX IF NOT EXISTS wis_building_time_idx ON water_independence_scores (building_id, computed_at DESC);
CREATE INDEX IF NOT EXISTS wis_ward_idx ON water_independence_scores (ward_id, computed_at DESC);

CREATE TABLE IF NOT EXISTS water_independence_components (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    score_id uuid NOT NULL REFERENCES water_independence_scores(id) ON DELETE CASCADE,
    component_key text NOT NULL,
    raw_value numeric(14,4) NOT NULL DEFAULT 0,
    normalized_score numeric(6,2) NOT NULL CHECK (normalized_score >= 0 AND normalized_score <= 100),
    weight numeric(5,4) NOT NULL CHECK (weight >= 0 AND weight <= 1),
    weighted_contribution numeric(6,2) NOT NULL DEFAULT 0,
    notes text NOT NULL DEFAULT ''
);

-- 2. Spatial-Graph Water Allocation
CREATE TABLE IF NOT EXISTS allocation_nodes (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    building_id uuid REFERENCES building(id),
    ward_id text NOT NULL DEFAULT '',
    h3_index text NOT NULL DEFAULT '',
    node_type text NOT NULL CHECK (node_type IN (
        'residential', 'commercial', 'campus', 'underground_sump', 'overhead_tank',
        'rwh_structure', 'recharge_pit', 'tanker_depot', 'municipal_point', 'distribution_point'
    )),
    name text NOT NULL,
    location geography(Point, 4326),
    elevation_m double precision NOT NULL DEFAULT 0,
    capacity_litres numeric(14,4) NOT NULL DEFAULT 0,
    available_litres numeric(14,4) NOT NULL DEFAULT 0,
    demand_litres numeric(14,4) NOT NULL DEFAULT 0,
    water_quality_status text NOT NULL DEFAULT 'POTABLE' CHECK (water_quality_status IN ('POTABLE', 'NON_POTABLE_RWH', 'TREATED_GREYWATER', 'RESTRICTED')),
    transfer_permitted boolean NOT NULL DEFAULT true,
    created_at timestamptz NOT NULL DEFAULT now()
);

CREATE INDEX IF NOT EXISTS alloc_nodes_ward_idx ON allocation_nodes (ward_id);
CREATE INDEX IF NOT EXISTS alloc_nodes_geom_gist_idx ON allocation_nodes USING gist (location);

CREATE TABLE IF NOT EXISTS allocation_edges (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    from_node_id uuid NOT NULL REFERENCES allocation_nodes(id) ON DELETE CASCADE,
    to_node_id uuid NOT NULL REFERENCES allocation_nodes(id) ON DELETE CASCADE,
    transfer_mode text NOT NULL CHECK (transfer_mode IN ('tanker', 'hydraulic_overflow')),
    distance_km double precision NOT NULL DEFAULT 0 CHECK (distance_km >= 0),
    travel_time_min double precision NOT NULL DEFAULT 0 CHECK (travel_time_min >= 0),
    cost_per_kl numeric(10,2) NOT NULL DEFAULT 0,
    pipe_capacity_lph double precision NOT NULL DEFAULT 0,
    elevation_drop_m double precision NOT NULL DEFAULT 0,
    hydraulically_feasible boolean NOT NULL DEFAULT false,
    active boolean NOT NULL DEFAULT true
);

CREATE TABLE IF NOT EXISTS allocation_plans (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    ward_id text NOT NULL DEFAULT '',
    transfer_mode text NOT NULL CHECK (transfer_mode IN ('tanker', 'hydraulic_overflow', 'combined')),
    status text NOT NULL DEFAULT 'PENDING_APPROVAL' CHECK (status IN ('PENDING_APPROVAL', 'APPROVED', 'REJECTED', 'EXECUTED')),
    total_allocated_litres numeric(14,4) NOT NULL DEFAULT 0,
    total_unmet_demand_litres numeric(14,4) NOT NULL DEFAULT 0,
    estimated_total_cost numeric(12,2) NOT NULL DEFAULT 0,
    is_simulated boolean NOT NULL DEFAULT false,
    created_by text NOT NULL DEFAULT '',
    created_at timestamptz NOT NULL DEFAULT now()
);

CREATE TABLE IF NOT EXISTS allocation_plan_items (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    plan_id uuid NOT NULL REFERENCES allocation_plans(id) ON DELETE CASCADE,
    supply_node_id text NOT NULL,
    demand_node_id text NOT NULL,
    transfer_mode text NOT NULL,
    recommended_litres numeric(14,4) NOT NULL CHECK (recommended_litres >= 0),
    distance_km double precision NOT NULL DEFAULT 0,
    estimated_cost numeric(12,2) NOT NULL DEFAULT 0,
    feasible boolean NOT NULL DEFAULT true,
    water_quality_status text NOT NULL DEFAULT 'POTABLE',
    evidence_confidence numeric(5,4) NOT NULL DEFAULT 1.0,
    explanation text NOT NULL DEFAULT '',
    rejected_reason text NOT NULL DEFAULT ''
);

CREATE TABLE IF NOT EXISTS allocation_approvals (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    plan_id uuid NOT NULL REFERENCES allocation_plans(id) ON DELETE CASCADE,
    decision text NOT NULL CHECK (decision IN ('APPROVED', 'REJECTED')),
    actor text NOT NULL,
    reason text NOT NULL DEFAULT '',
    decided_at timestamptz NOT NULL DEFAULT now()
);

-- 3. Verifiable Water Credit Ledger (strictly separate from audit_ledger_entry)
CREATE TABLE IF NOT EXISTS water_credit_accounts (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    building_id uuid NOT NULL UNIQUE REFERENCES building(id),
    organisation_id uuid REFERENCES organisations(id),
    ward_id text NOT NULL DEFAULT '',
    provisional_balance numeric(14,4) NOT NULL DEFAULT 0 CHECK (provisional_balance >= 0),
    finalized_balance numeric(14,4) NOT NULL DEFAULT 0 CHECK (finalized_balance >= 0),
    total_issued numeric(14,4) NOT NULL DEFAULT 0,
    total_transferred_out numeric(14,4) NOT NULL DEFAULT 0,
    total_transferred_in numeric(14,4) NOT NULL DEFAULT 0,
    total_redeemed numeric(14,4) NOT NULL DEFAULT 0,
    updated_at timestamptz NOT NULL DEFAULT now()
);

CREATE TABLE IF NOT EXISTS water_credit_transactions (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    seq bigint NOT NULL UNIQUE CHECK (seq >= 0),
    tx_type text NOT NULL CHECK (tx_type IN ('ISSUE', 'FINALIZE', 'TRANSFER', 'REDEEM', 'REVERSAL', 'EXPIRE')),
    source_account_id text NOT NULL,
    destination_account_id text NOT NULL,
    quantity numeric(14,4) NOT NULL CHECK (quantity > 0),
    unit text NOT NULL DEFAULT 'kL_credit',
    credit_state text NOT NULL DEFAULT 'FINALIZED' CHECK (credit_state IN ('PROVISIONAL', 'FINALIZED', 'REVERSED')),
    evidence_ref text NOT NULL,
    actor text NOT NULL,
    authorization_ref text NOT NULL DEFAULT '',
    reversal_of_tx_id uuid REFERENCES water_credit_transactions(id),
    prev_hash char(64) NOT NULL,
    tx_hash char(64) NOT NULL,
    is_simulated boolean NOT NULL DEFAULT true,
    created_at timestamptz NOT NULL DEFAULT now(),
    UNIQUE (tx_type, evidence_ref)
);

CREATE INDEX IF NOT EXISTS credit_tx_seq_idx ON water_credit_transactions (seq DESC);

-- 4. Operational Rainwater Bank
CREATE TABLE IF NOT EXISTS bank_participants (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    building_id uuid NOT NULL UNIQUE REFERENCES building(id),
    organisation_id uuid REFERENCES organisations(id),
    ward_id text NOT NULL DEFAULT '',
    participant_type text NOT NULL DEFAULT 'residential_society',
    allow_surplus_sharing boolean NOT NULL DEFAULT false,
    allow_tanker_receiving boolean NOT NULL DEFAULT true,
    essential_reserve_litres numeric(14,4) NOT NULL DEFAULT 2000,
    safety_margin_litres numeric(14,4) NOT NULL DEFAULT 500,
    status text NOT NULL DEFAULT 'ACTIVE' CHECK (status IN ('ACTIVE', 'SUSPENDED', 'INACTIVE')),
    enrolled_at timestamptz NOT NULL DEFAULT now()
);

CREATE TABLE IF NOT EXISTS surplus_offers (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    building_id uuid NOT NULL REFERENCES building(id),
    ward_id text NOT NULL DEFAULT '',
    eligible_surplus_litres numeric(14,4) NOT NULL CHECK (eligible_surplus_litres >= 0),
    water_quality_status text NOT NULL DEFAULT 'NON_POTABLE_RWH',
    evidence_ref text NOT NULL DEFAULT '',
    status text NOT NULL DEFAULT 'OPEN' CHECK (status IN ('OPEN', 'MATCHED', 'FULFILLED', 'CANCELLED')),
    created_at timestamptz NOT NULL DEFAULT now()
);

CREATE TABLE IF NOT EXISTS water_demand_requests (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    building_id uuid NOT NULL REFERENCES building(id),
    ward_id text NOT NULL DEFAULT '',
    requested_litres numeric(14,4) NOT NULL CHECK (requested_litres > 0),
    required_quality text NOT NULL DEFAULT 'NON_POTABLE_RWH',
    priority integer NOT NULL DEFAULT 1,
    status text NOT NULL DEFAULT 'OPEN' CHECK (status IN ('OPEN', 'MATCHED', 'FULFILLED', 'CANCELLED')),
    created_at timestamptz NOT NULL DEFAULT now()
);

CREATE TABLE IF NOT EXISTS transfer_confirmations (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    plan_id uuid REFERENCES allocation_plans(id),
    from_building_id uuid NOT NULL REFERENCES building(id),
    to_building_id uuid NOT NULL REFERENCES building(id),
    delivered_litres numeric(14,4) NOT NULL CHECK (delivered_litres >= 0),
    evidence_ref text NOT NULL DEFAULT '',
    credit_tx_id uuid REFERENCES water_credit_transactions(id),
    confirmed_by text NOT NULL,
    confirmed_at timestamptz NOT NULL DEFAULT now()
);
