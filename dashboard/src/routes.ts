/** The screen registry: one source of truth for the sidebar, page kickers and the landing directory. */

export type RouteId =
  | 'story' | 'overview' | 'map' | 'readings' | 'escrows' | 'ledger'
  | 'buildings' | 'accounting' | 'sensors'
  | 'water-intel' | 'ml-intel' | 'geo-analytics' | 'v2-proof'
  | 'bank' | 'allocation' | 'credits'
  | 'twin' | 'city' | 'sim3d';

export interface Route { id: RouteId; label: string; group: string; title: string; description: string }
export interface NavRoute extends Route { index: string }

export const ROUTES: Route[] = [
  { id: 'story', label: 'Story', group: 'Simulation', title: 'Story simulation', description: 'Run a rainfall scenario end to end and watch the backend verify it, step by step.' },
  { id: 'overview', label: 'Overview', group: 'Monitoring', title: 'Overview', description: 'System health at a glance, calculated by the backend.' },
  { id: 'map', label: 'Map', group: 'Monitoring', title: 'Map', description: 'H3 cells coloured by their verification state.' },
  { id: 'readings', label: 'Readings', group: 'Monitoring', title: 'Readings', description: 'Every telemetry reading with the verdict the backend reached.' },
  { id: 'escrows', label: 'Escrows', group: 'Monitoring', title: 'Escrows', description: 'Readings held back until neighbours or radar corroborate them.' },
  { id: 'ledger', label: 'Ledger', group: 'Monitoring', title: 'Audit ledger', description: 'Tamper-evident record of every decision.' },
  { id: 'buildings', label: 'Buildings & Sources', group: 'Building Ops', title: 'Building management', description: 'Register buildings, water sources, and calibrated storage tanks.' },
  { id: 'accounting', label: 'Water Accounting', group: 'Building Ops', title: 'Building water account', description: 'Reconcile inflows, consumption, storage changes, and unexplained differences.' },
  { id: 'sensors', label: 'Sensor Health', group: 'Building Ops', title: 'Sensor health & maintenance', description: 'Device connectivity, drift warnings, calibration status, and revocation.' },
  { id: 'water-intel', label: 'Water Metrics & Sankey', group: 'Analytics & ML', title: 'Water intelligence & Sankey', description: 'Executive water metrics, Sankey water balance, and formula catalog.' },
  { id: 'ml-intel', label: 'ML Intelligence', group: 'Analytics & ML', title: 'ML intelligence & forecasting', description: 'Advisory forecasts, confidence intervals, anomalies, and drift monitoring.' },
  { id: 'geo-analytics', label: 'Geospatial Layers', group: 'Analytics & ML', title: 'Geospatial analytics', description: 'Multi-layer H3 spatial distribution, storage risk, and demand analysis.' },
  { id: 'v2-proof', label: 'Proof-Carrying v2', group: 'Analytics & ML', title: 'VarunaSetu v2 Proof Core', description: 'Differentiable Hydro-GeoAI, HydroSheaf, Spectral Conformal, Hodge Auditor, and Z3/Tropical Safety Kernel.' },
  { id: 'bank', label: 'Rainwater Bank', group: 'Rainwater Bank', title: 'Operational Rainwater Bank', description: 'Eligible surplus discovery, demand matching, and evidence-backed settlements.' },
  { id: 'allocation', label: 'Allocation', group: 'Rainwater Bank', title: 'Spatial-graph allocation', description: 'Separate tanker routing and hydraulic overflow feasibility with manual approval.' },
  { id: 'credits', label: 'Water Credits', group: 'Rainwater Bank', title: 'Verifiable water credit ledger', description: 'Evidence-backed, hash-chained incentive ledger separate from telemetry audit.' },
  { id: 'twin', label: 'Digital Twin', group: 'City & Twin', title: 'Urban water digital twin', description: 'Run 14+ configurable water-stress and fault scenarios with ground-truth evaluation.' },
  { id: 'city', label: 'City Intelligence', group: 'City & Twin', title: 'City water intelligence', description: 'Privacy-safe H3 spatial aggregation across participating buildings.' },
  { id: 'sim3d', label: '3D Studio', group: 'City & Twin', title: '3D water simulation studio', description: 'Interactive 3D views of buildings, accounting, allocation and credits, backed by live simulation runs.' },
];

/** Numbered navigation: every screen gets a stable index (01–14) used by sidebar and page kickers. */
export const NAV: NavRoute[] = ROUTES.map((r, i) => ({ ...r, index: String(i + 1).padStart(2, '0') }));
