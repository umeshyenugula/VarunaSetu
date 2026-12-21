import { apiBase } from '../config';

export interface PlatformBuilding {
  id: string;
  external_id: string;
  organisation_id?: string;
  name: string;
  category: string;
  address?: string;
  h3_index: string;
  roof_area_m2: number;
  runoff_coeff: number;
  capacity_litres: number;
  archived_at?: string;
}

export interface WaterSource {
  id: string;
  building_id: string;
  source_type: 'municipal' | 'borewell' | 'tanker' | 'rainwater';
  name: string;
  measurement_boundary: string;
  active: boolean;
}

export interface TankItem {
  id: string;
  building_id: string;
  name: string;
  category: string;
  geometry_type: string;
  capacity_litres: number;
}

export interface WaterAccount {
  id: string;
  building_id: string;
  period_type: string;
  period_start: string;
  period_end: string;
  opening_storage_litres: number;
  municipal_inflow_litres: number;
  borewell_inflow_litres: number;
  tanker_inflow_litres: number;
  rainwater_inflow_litres: number;
  total_inflow_litres: number;
  consumption_litres: number;
  known_outflow_litres: number;
  measured_overflow_litres: number;
  confirmed_loss_litres: number;
  closing_storage_litres: number;
  unexplained_diff_litres: number;
  status: string;
  data_completeness: number;
  is_simulated: boolean;
  findings?: string[];
}

export interface DeviceRecord {
  id: string;
  building_id: string;
  revoked_at?: string;
  created_at: string;
}

export interface DeviceHealth {
  device_id: string;
  building_id: string;
  health_status: string;
  last_seen_at?: string;
  battery_pct?: number;
  drift_score?: number;
  missing_reading_count: number;
  invalid_signature_count: number;
  calibration_due_at?: string;
}

export interface ScenarioSpec {
  id: string;
  name: string;
  category: string;
  description: string;
  steps: number;
}

export interface TwinRun {
  id: string;
  scenario_id: string;
  seed: number;
  status: string;
  sim_clock_current: string;
  step_count: number;
  max_steps: number;
  buildings: Array<{
    id: string;
    name: string;
    category: string;
    h3_index: string;
    tank_capacity_l: number;
    storage_litres: number;
    sensor_health: string;
  }>;
  events: Array<{
    sim_time: string;
    building_id: string;
    decision: string;
    reason: string;
    reported_litres: number;
    latency_ms: number;
  }>;
}

export interface EvaluationReport {
  run_id: string;
  scenario_id: string;
  seed: number;
  total_observations: number;
  true_positives: number;
  true_negatives: number;
  false_positives: number;
  false_negatives: number;
  precision: number;
  recall: number;
  f1_score: number;
  false_acceptance_rate: number;
  false_quarantine_rate: number;
  mean_measurement_error_litres: number;
  avg_verification_latency_ms: number;
  scenario_success_rate: number;
  known_limitations_note?: string;
}

export interface WISComponent {
  component_key: string;
  label: string;
  raw_value: number;
  normalized_score: number;
  weight: number;
  weighted_contribution: number;
  notes: string;
}

export interface WISResult {
  id: string;
  building_id: string;
  model_version: string;
  overall_score: number;
  status: string;
  confidence_level: number;
  data_completeness: number;
  storage_resilience_days: number;
  groundwater_dependency_ratio: number;
  components: WISComponent[];
  vulnerabilities?: string[];
  interventions?: string[];
}

export interface AllocPlan {
  id: string;
  ward_id: string;
  transfer_mode: string;
  status: string;
  total_allocated_litres: number;
  total_unmet_demand_litres: number;
  estimated_total_cost: number;
  items?: Array<{
    supply_node_id: string;
    demand_node_id: string;
    transfer_mode: string;
    recommended_litres: number;
    distance_km: number;
    estimated_cost: number;
    explanation: string;
  }>;
  rejected_alternatives?: Array<{
    supply_node_id: string;
    demand_node_id: string;
    reason: string;
  }>;
}

export interface CreditTransaction {
  id: string;
  seq: number;
  tx_type: string;
  source_account_id: string;
  destination_account_id: string;
  quantity: number;
  unit: string;
  credit_state: string;
  evidence_ref: string;
  tx_hash: string;
  is_simulated: boolean;
}

export interface BankSurplusOffer {
  id: string;
  building_id: string;
  ward_id: string;
  eligible_surplus_litres: number;
  water_quality_status: string;
  status: string;
}

export interface BankDemandRequest {
  id: string;
  building_id: string;
  ward_id: string;
  requested_litres: number;
  required_quality: string;
  priority: number;
  status: string;
}

export interface CityOverview {
  period_start: string;
  period_end: string;
  registered_buildings: number;
  reporting_buildings: number;
  data_completeness: number;
  municipal_litres: number;
  borewell_litres: number;
  tanker_litres: number;
  rainwater_litres: number;
  total_inflow_litres: number;
  consumption_litres: number;
  aggregate_storage_litres: number;
  buildings_requiring_review: number;
  active_devices: number;
  healthy_devices: number;
  coverage_limitation: string;
  cells: Array<{
    h3_index: string;
    resolution: number;
    registered_buildings: number;
    reporting_buildings: number;
    data_completeness: number;
    municipal_share: number;
    borewell_share: number;
    tanker_share: number;
    rainwater_share: number;
    storage_risk_score: number;
    unexplained_diff_litres: number;
  }>;
}

function platformUrl(path: string): string {
  const base = apiBase();
  if (base === '/api' && typeof window !== 'undefined' && window.location.port === '8091') {
    return path;
  }
  return `${base}${path}`;
}

async function reqJSON<T>(path: string, init?: RequestInit): Promise<T> {
  const res = await fetch(platformUrl(path), {
    ...init,
    headers: {
      Accept: 'application/json',
      'Content-Type': 'application/json',
      ...(init?.headers ?? {}),
    },
  });
  if (!res.ok) {
    const text = await res.text().catch(() => '');
    throw new Error(text || `${path} returned HTTP ${res.status}`);
  }
  return (await res.json()) as T;
}

export const platformApi = {
  listBuildings: () => reqJSON<{ items: PlatformBuilding[] }>('/api/v1/buildings'),
  createBuilding: (b: Partial<PlatformBuilding>) =>
    reqJSON<PlatformBuilding>('/api/v1/buildings', { method: 'POST', body: JSON.stringify(b) }),
  listSources: (bldgId: string) => reqJSON<{ items: WaterSource[] }>(`/api/v1/buildings/${bldgId}/sources`),
  createSource: (bldgId: string, s: Partial<WaterSource>) =>
    reqJSON<WaterSource>(`/api/v1/buildings/${bldgId}/sources`, { method: 'POST', body: JSON.stringify(s) }),
  listTanks: (bldgId: string) => reqJSON<{ items: TankItem[] }>(`/api/v1/buildings/${bldgId}/tanks`),
  reconcile: (bldgId: string, periodType = 'daily') =>
    reqJSON<WaterAccount>(`/api/v1/buildings/${bldgId}/reconciliation`, {
      method: 'POST',
      body: JSON.stringify({ period_type: periodType }),
    }),
  getWaterAccounts: (bldgId: string) => reqJSON<{ items: WaterAccount[] }>(`/api/v1/buildings/${bldgId}/water-account`),
  listDevices: () => reqJSON<{ items: DeviceRecord[] }>('/api/v1/devices'),
  getDeviceHealth: (devId: string) => reqJSON<DeviceHealth>(`/api/v1/devices/${devId}/health`),
  listScenarios: () => reqJSON<{ items: ScenarioSpec[] }>('/api/v1/scenarios'),
  startSim: (scenario_id: string, seed = 42, auto_step = false, overrides?: Record<string, unknown>) =>
    reqJSON<TwinRun>('/api/v1/simulation/start', {
      method: 'POST',
      body: JSON.stringify({ scenario_id, seed, auto_step, overrides }),
    }),
  stepSim: (runId: string) => reqJSON<TwinRun>(`/api/v1/simulation/step?run_id=${runId}`, { method: 'POST' }),
  pauseSim: (runId: string) => reqJSON<TwinRun>(`/api/v1/simulation/pause?run_id=${runId}`, { method: 'POST' }),
  resumeSim: (runId: string) => reqJSON<TwinRun>(`/api/v1/simulation/resume?run_id=${runId}`, { method: 'POST' }),
  stopSim: (runId: string) => reqJSON<TwinRun>(`/api/v1/simulation/stop?run_id=${runId}`, { method: 'POST' }),
  evaluateSim: (runId: string) => reqJSON<EvaluationReport>(`/api/v1/simulation/evaluations?run_id=${runId}`, { method: 'POST' }),
  cityIntelligence: (res = 9) => reqJSON<CityOverview>(`/api/v1/city/water-intelligence?resolution=${res}`),
  reportCsvUrl: (bldgId: string) => `${apiBase()}/api/v1/reports/building/${bldgId}?format=csv`,
  reportJsonUrl: (bldgId: string) => `${apiBase()}/api/v1/reports/building/${bldgId}`,
  getBuildingWIS: (bldgId: string) => reqJSON<WISResult>(`/api/v1/buildings/${bldgId}/water-independence`),
  recalcWIS: (bldgId: string) => reqJSON<WISResult>('/api/v1/water-independence/recalculate', { method: 'POST', body: JSON.stringify({ building_id: bldgId }) }),
  listAllocPlans: (wardId = 'all') => reqJSON<{ items: AllocPlan[] }>(`/api/v1/allocation/ward/${wardId}`),
  createAllocPlan: (ward_id: string, transfer_mode: string) =>
    reqJSON<AllocPlan>('/api/v1/allocation/plan', { method: 'POST', body: JSON.stringify({ ward_id, transfer_mode, is_simulated: true }) }),
  approveAllocPlan: (id: string) => reqJSON<AllocPlan>(`/api/v1/allocation/plans/${id}/approve`, { method: 'POST', body: JSON.stringify({ reason: 'Approved in dashboard' }) }),
  rejectAllocPlan: (id: string) => reqJSON<AllocPlan>(`/api/v1/allocation/plans/${id}/reject`, { method: 'POST', body: JSON.stringify({ reason: 'Rejected in dashboard' }) }),
  listCreditTxs: () => reqJSON<{ items: CreditTransaction[]; disclaimer: string }>('/api/v1/credits/transactions'),
  verifyCreditLedger: () => reqJSON<{ valid: boolean; tx_count: number; disclaimer: string }>('/api/v1/credits/ledger/verify'),
  listBankSurplus: () => reqJSON<{ items: BankSurplusOffer[] }>('/api/v1/bank/surplus'),
  listBankDemand: () => reqJSON<{ items: BankDemandRequest[] }>('/api/v1/bank/demand'),
  matchBank: (ward_id = '') => reqJSON<AllocPlan>('/api/v1/bank/match', { method: 'POST', body: JSON.stringify({ ward_id }) }),
  seedDemo100: () => reqJSON<{ seeded_buildings: number; total_buildings: number; surplus_offers: number; demand_requests: number }>('/api/v1/demo/seed', { method: 'POST', body: JSON.stringify({ count: 100 }) }),
  getExecutiveMetrics: () => reqJSON<{
    version: string; data_class: string; buildings_count: number; reconciled_buildings: number;
    total_collected_rwh_l: number; total_municipal_l: number; total_borewell_l: number; total_tanker_l: number;
    verified_volume_l: number; verified_fraction: number | null; current_storage_l: number; max_capacity_l: number;
    total_consumption_l: number; estimated_losses_l: number;
    data_insulation?: {
      verified_volume_l: number; escrowed_volume_l: number; quarantined_volume_l: number;
      verified_fraction: number | null; escrowed_fraction: number | null; quarantined_fraction: number | null;
      simulated_records_isolated: number; real_records_count: number;
      provenance_separation: string; missing_data_policy: string; advisory_ml_isolated: boolean;
    };
    sankey: {
      rainfall_potential_l: number; rooftop_runoff_l: number; collected_rwh_l: number;
      municipal_l: number; borewell_l: number; tanker_l: number; storage_l: number;
      consumption_l: number; unaccounted_l: number;
    };
  }>('/api/v1/metrics/executive'),
  getMetricsCatalog: () => reqJSON<{ version: string; items: Array<{ metric_id: string; domain: string; formula: string; unit: string; missing_data_policy: string }> }>('/api/v1/metrics/catalog'),
  getMLModels: () => reqJSON<{ advisory_note: string; items: Array<{ model_id: string; model_name: string; model_type?: string; why_chosen?: string; version: string; status: string; drift_status: string; eval_metrics: Record<string, number> }> }>('/api/v1/ml/models'),
  runMLPrediction: () => reqJSON<{ advisory_only: boolean; forecasts: Array<{ id: string; model_id: string; horizon: string; value: number | null; lower_95: number | null; upper_95: number | null; unit: string; data_class: string; explanation: string }>; anomalies: Array<{ id: string; anomaly_type: string; score: number; flagged: boolean; explanation: string }> }>('/api/v1/ml/predict', { method: 'POST', body: JSON.stringify({}) }),
  listMLForecasts: () => reqJSON<{ items: Array<{ id: string; model_id: string; horizon: string; value: number | null; lower_95: number | null; upper_95: number | null; unit: string; data_class: string; explanation: string }> }>('/api/v1/ml/forecasts'),
  listMLAnomalies: () => reqJSON<{ items: Array<{ id: string; anomaly_type: string; score: number; flagged: boolean; explanation: string; detected_at: string }> }>('/api/v1/ml/anomalies'),
  getV2Architecture: () => reqJSON<{ framework: string; contract: string; invariant: string; planes: Array<{ tier: string; role: string }>; stages: string[] }>('/api/v2/architecture'),
  getV2Ablation: () => reqJSON<{ items: Array<{ id: string; name: string; sybil_f1: number; storm_frr: number; mass_err: number; hodge_recall: number; certified: boolean }> }>('/api/v2/ablation'),
  runV2Verify: (rain_mm: number, sybil_boost_mm: number, cycle_flow: number) =>
    reqJSON<{
      verified_at: string;
      catchment_prior: { artifact: string; root_stac: string };
      mass_balance: { artifact: string; max_abs_residual: number; continuity_certified: boolean };
      reachability_tubes?: Record<string, [number, number]>;
      peer_prediction?: { artifact: string; s_proper: number; sheaf_penalty: number; payout_utility: number; honest_baseline_utility: number; strategic_lie_penalized: boolean };
      sheaf_coboundary: { artifact: string; dirichlet_energy: number; sheaf_flagged: boolean; edge_residuals?: Array<{ u: string; v: string; fu: number; fv: number; xu: number; xv: number; delta_e: number }> };
      conformal_audit: { artifact: string; n_eff: number; q_hat: number; verdict: string };
      hodge_cycle: { artifact: string; f: number[]; f_grad: number[]; f_curl: number[]; f_harm: number[]; circularity_fraud_ratio: number; wash_trading_flagged: boolean; orthogonality_residual: number };
      dispatch_opt: { artifact: string; b_max: number; v_cap: number; cbf_margin: number; safety_certified: boolean; safety_proof_smt2: string };
      ledger_ckpt: { artifact: string; root_hex: string; sig_hex: string };
    }>('/api/v2/verify/run', { method: 'POST', body: JSON.stringify({ rain_mm, sybil_boost_mm, cycle_flow }) }),
  checkV2Bundle: (bundle: unknown) =>
    reqJSON<{ all_passed: boolean; checks: Array<{ certificate: string; pass: boolean; detail: string }> }>('/api/v2/verify/check', {
      method: 'POST',
      body: JSON.stringify(bundle),
    }),
};
