# VarunaSetu Extension Audit (Phase 0 Baseline)

**Audit Date:** 2026-12-05  
**Repository:** `hydroledger-repo` (VarunaSetu)

## 1. Baseline Verification Results

| Component | Command | Result | Notes |
| --- | --- | --- | --- |
| Go Core & Ledger | `go test ./hydroledger/... ./ledger/...` | **PASS** | `verifier`, `verifier/identity`, `verifier/spatial`, `ledger` all pass |
| Go Service & CitySim | `go test ./service ./citysim` | **PASS (DB skipped)** | Unit tests pass; DB integration tests skip when Docker daemon is stopped and `HYDROLEDGER_TEST_DATABASE_URL` is unset |
| Go Binaries | `go build ./cmd/server ./cmd/citysim` | **PASS** | Both `cmd/server` and `cmd/citysim` compile cleanly |
| Frontend Dashboard | `cd dashboard && npm test -- --run` | **PASS** | 4 test files, 23 tests passed |
| Frontend Build | `cd dashboard && npm run build` | **PASS** | `tsc -b && vite build` succeeded in 553ms |
| Python Sim | `python -m unittest discover -s sim/tests -t . -v` | **PASS** | 70 tests passed |
| Python Alloc | `python -m unittest discover -t . -s alloc -p "test*.py" -v` | **ERROR** | `ModuleNotFoundError: No module named 'networkx'` in host Python 3.12 |

---

## 2. Inventory by Status

### A. Fully Implemented & Working
1. **Rainwater Verification Core (`hydroledger/verifier/`)**:
   - Stateless `Verifier.Evaluate()` with physical upper bound (`R_max = Alpha * RadarMM + BetaMM`), catchment/tank capacity checks, robust median/MAD spatial z-score over H3 peers, and three-state decisions (`ACCEPT`, `PROVISIONAL_ESCROW`, `QUARANTINE`) with machine-readable reason codes.
   - Escrow state machine supporting radar corroboration, H3 neighbor corroboration, and TTL expiry.
2. **Cryptographic Device Identity (`hydroledger/verifier/identity/`)**:
   - Ed25519 keypairs, canonical domain-separated length-prefixed signing, timestamp freshness window, and nonce replay protection.
3. **H3 Spatial Indexing (`hydroledger/verifier/spatial/`)**:
   - Resolution-9 H3 cell mapping and k-ring neighbor computation via `uber/h3-go/v4`.
4. **Tamper-Evident Audit Ledger (`ledger/`)**:
   - Canonical SHA-256 hash chain (`Append`), Ed25519 checkpoint signing, and chain verification.
5. **Go HTTP Service (`service/`, `cmd/server/`)**:
   - Signed telemetry ingestion (`POST /telemetry/readings`) with durable idempotency (`device_id`, `idempotency_key`, `payload_hash`), serializable transactions, capacity reservation, and transactional audit-chain appends.
   - Read endpoints: `GET /telemetry/readings`, `GET /telemetry/readings/{id}`, `GET /escrows`, `GET /escrows/{id}`, `GET /cells`, `GET /cells/{h3_index}/status`, `GET /ledger/entries`, `GET /analytics/summary`, `GET /healthz`.
   - Durable H3 neighbor corroboration (`service/neighbors.go`) and background escrow expiry worker (`StartExpiryWorker` / `Sweep`).
6. **PostgreSQL + PostGIS Schema (`migrations/001_service.sql`, `002_ledger.sql`, `003_audit_event_ref_idx.sql`)**:
   - Tables: `building`, `device`, `telemetry_reading`, `verification_decision`, `escrow_record`, `ledger_entry`, `audit_ledger_entry`, `audit_ledger_checkpoint`.
   - Append-only / immutability triggers on `telemetry_reading` and `verification_decision`.
7. **CitySim (`citysim/`, `cmd/citysim/`)**:
   - Virtual Hyderabad (37 H3 cells, 210 devices), 12 scripted rainfall/attack scenarios driving the real `POST /telemetry/readings` pipeline, virtual clock, and self-contained judge UI.
8. **React/Vite Dashboard (`dashboard/`)**:
   - Live-only UI (`Story`, `Overview`, `Map`, `Readings`, `Escrows`, `Ledger`) plus standalone `docs/` bundle.

### B. Partially Implemented
1. **Device Enrollment & Management**:
   - `device` table exists and `Repository.PublicKey` / `IsRevoked` read from it, but there is no production HTTP API for enrolling, updating, or revoking devices (only `simulatorProvision` and `citysim/provision.go` write directly to DB).
2. **Audit Ledger Verification API**:
   - `ledger/` package implements cryptographic verification and `citysim` exposes `/sim/ledger/verify`, while `cmd/server` only exposes `GET /ledger/entries` (no `POST /ledger/verify` or checkpoint management endpoint).
3. **Water Allocation (`alloc/`)**:
   - Standalone Python NetworkX min-cost flow prototype (`ACCEPT`-only), not integrated into the Go backend or dashboard.

### C. Documented / Needed for Building-to-City Platform (Not Yet Implemented)
1. **Organisations, Memberships & RBAC**: No `organisation` or `membership` tables, no user authentication/RBAC middleware, no org-level data isolation.
2. **Full Building Registry**: Current `building` table only has `id`, `external_id`, `capacity_litres`, `reserved_litres`, `location`. Missing name, category, address, roof surface type, runoff coefficient, occupancy metadata, archive flag, and privacy controls.
3. **Multi-Source Water Intelligence**: Only rooftop rainwater harvesting is modeled. Municipal water, borewell/groundwater extraction, and water tanker deliveries (with claimed vs. measured discrepancy) do not exist.
4. **Storage & Tank Management**: Single `capacity_litres`/`reserved_litres` on `building` instead of multi-tank support with geometry (rectangular, cylindrical, custom calibration table) and calibrated level-to-volume readings.
5. **Building Water Accounting Engine**: No `S_opening + I = S_closing + O + D` reconciliation engine, no hourly/daily/monthly accounting periods, no double-counting prevention, no explicit account statuses (`COMPLETE`, `PARTIAL`, `REVIEW_REQUIRED`, `INSUFFICIENT_EVIDENCE`).
6. **Extended Source-Specific Verification & Evidence Provenance**: No source-specific policies for municipal, borewell, tanker, or tank-level readings; no unified `evidence_records` lineage.
7. **Sensor Health & Maintenance**: No `HEALTHY` / `DEGRADED` / `OFFLINE` / `CALIBRATION_REQUIRED` / `REVOKED` / `UNKNOWN` classification, calibration history, or maintenance records.
8. **Multi-Source Urban Digital Twin & 10 Scenarios + Ground Truth Evaluator**: `citysim` only simulates rainfall and rooftop tanks; no municipal/borewell/tanker/consumption dynamics, no simulation control API on the main platform, no hidden-ground-truth confusion-matrix evaluator for the 10 multi-source scenarios.
9. **City Water Intelligence**: `GET /cells` only returns `h3Index`, `state`, `readings`. Missing building counts, reporting completeness, source-wise dependency breakdown, storage risk, RWH performance, and privacy-safe public aggregation.
10. **Extended Dashboard & Reporting**: Missing Building Management, Water Sources, Water Accounting, Sensor Health, Urban Digital Twin, City Intelligence, and downloadable Reports & Evidence views.

### D. Broken / Environment Notes
- Host Python 3.12 lacks `networkx` (blocks `alloc/test_alloc.py` on host without venv/Docker).
- Docker Desktop daemon is not running in the current environment, so live PostGIS container tests in `service` and `citysim` skip cleanly rather than failing.
- Legacy root `.patch` files (`changes.patch`, `changes-1.patch`, `changes (3).patch`, `ui-enhancement-v2.patch`, `varunasetu-redesign.patch`) exist in repo root and should be left untouched.

### E. Reusable Foundations
- `hydroledger/verifier` (rainwater verification core — preserve intact).
- `hydroledger/verifier/identity` (Ed25519 envelope & replay protection — preserve intact).
- `hydroledger/verifier/spatial` (H3 indexing — extend for city intelligence).
- `ledger` (SHA-256 hash chain — reuse for all new audit/evidence events).
- `service` (HTTP server, `decodeStrict`, `writeJSON`, `writeError`, `Repository` transaction pattern, `signedTelemetryMiddleware`).
- `dashboard` (`ui.tsx` components, `router.ts`, `api/client.ts`, `brand/`).
