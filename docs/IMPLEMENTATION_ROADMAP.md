# VarunaSetu Implementation Roadmap

This roadmap sequences the extension of VarunaSetu from a rooftop rainwater telemetry prototype into a unified **Building-to-City Water Intelligence and Verification Platform**, preserving all existing working modules.

## Phase 0 — Repository Audit & Baseline Verification (Completed)
- Inspect all Go, SQL, Python, and TypeScript/React modules.
- Run baseline tests (`go test`, `vitest`, `npm run build`, `python unittest`).
- Publish `docs/EXTENSION_AUDIT.md` and `docs/IMPLEMENTATION_ROADMAP.md`.

## Phase 1 — Domain Design & Database Migrations
- Create incremental SQL migrations (`migrations/004_platform_core.sql`, `005_accounting_and_twin.sql`) compatible with PostgreSQL 16 + PostGIS 3.4.
- Add tables for: `organisations`, `memberships`, `building_metadata` (extending `building` additively), `water_sources`, `meters`, `meter_calibrations`, `source_measurements`, `tanker_deliveries`, `tanks`, `tank_level_readings`, `consumption_points`, `consumption_readings`, `water_accounts`, `water_account_entries`, `reconciliation_results`, `evidence_records`, `device_health`, `maintenance_records`, `simulation_scenarios`, `simulation_runs`, `simulation_events`, `simulation_ground_truth`, `simulation_evaluations`, `city_aggregates`.
- Enforce foreign keys, UTC timestamps, explicit units, numeric/fixed-point volumes for accounting, and non-destructive archiving.

## Phase 2 — Building Registry, Organisations, RBAC & Water Source Management
- New Go domain packages (`platform/auth`, `platform/buildings`, `platform/sources`) wired into `service/` under `/api/v1/...`.
- Organisation management, membership & RBAC middleware (`platform_admin`, `org_admin`, `building_manager`, `device_operator`, `auditor`, `read_only_authority`).
- Building CRUD + non-destructive archive + privacy-safe public projection.
- Water sources: Municipal, Borewell/Groundwater, Water Tanker (claimed vs. independently measured), Rainwater Harvesting.

## Phase 3 — Tank Management & Measurement Boundaries
- New Go package `platform/tanks`.
- Multi-tank support per building (`underground`, `overhead`, `rainwater`, `other`).
- Geometry-aware level-to-volume calibration: rectangular, cylindrical (vertical/horizontal), and piecewise-linear custom calibration tables.
- Tank level ingestion, overflow tracking, and maintenance records.

## Phase 4 — Building Water Accounting & Reconciliation Engine
- New Go package `platform/accounting`.
- Deterministic implementation of `S_opening + I = S_closing + O + D`.
- Hourly, daily, and monthly reconciliation windows.
- Source-to-storage topology & boundary enforcement to prevent double counting.
- Explicit statuses: `COMPLETE`, `PARTIAL`, `REVIEW_REQUIRED`, `INSUFFICIENT_EVIDENCE`.
- Separation of confirmed physical losses, measured overflow, known consumption, and unexplained accounting difference.

## Phase 5 — Advanced Source-Specific Telemetry Verification & Sensor Health
- Extend verification (`platform/verification`) while preserving `hydroledger/verifier` for rainwater.
- Source-specific verification policies (municipal, borewell, tanker, tank level, rainwater) with evidence provenance records and `ACCEPT` / `PROVISIONAL_ESCROW` / `QUARANTINE` decisions.
- Sensor health & maintenance (`platform/sensors`): `HEALTHY`, `DEGRADED`, `OFFLINE`, `CALIBRATION_REQUIRED`, `REVOKED`, `UNKNOWN`, calibration expiry, drift warnings, invalid signature alerts.
- Device enrollment & revocation HTTP endpoints.

## Phase 6 — Urban Water Digital Twin, 10-Scenario Library & Ground Truth Evaluator
- New Go package `platform/twin` extending `citysim` concepts into multi-source building water state.
- Simulation clock (start, pause, resume, stop, speed, seed, reset, replay) separate from real system time.
- 10 real-world configurable scenarios feeding real signed/authenticated telemetry through the VarunaSetu verification and accounting pipeline.
- Ground Truth Evaluator (`platform/evaluator`) maintaining strict separation between hidden ground truth and reported telemetry, computing TP/TN/FP/FN, Precision, Recall, F1, FAR, FQR, measurement error, completeness, and latency.

## Phase 7 — City Water Intelligence & H3 Aggregation
- New Go package `platform/cityintel`.
- H3 resolution-based aggregation across participating buildings: registered vs. reporting count, data completeness, municipal/borewell/tanker/RWH dependency, storage-risk, RWH performance, unexplained differences, device health, and privacy-safe public summaries.

## Phase 8 — Dashboard & User Experience (`dashboard/`)
- Preserve existing design system and live-only philosophy.
- Add `/api/v1` client and views for: Overview, Building Management, Water Sources, Water Accounting, Telemetry Verification, Sensor Health, Urban Digital Twin, City Intelligence, and Reports & Evidence (downloadable JSON/CSV).

## Phase 9 — Integration, Security, Documentation & End-to-End Acceptance Verification
- Verify all 14 end-to-end acceptance workflows via automated Go + TypeScript tests.
- Complete all required `docs/*.md` files and update `README.md` to reflect only actually implemented and verified behavior.
