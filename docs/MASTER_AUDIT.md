# VarunaSetu Master Repository Audit

**Date:** 2026-12-07  
**Branch:** `feat/platform-hardening-v2` (branched from `master`)

## 1. Baseline Test Results
| Suite | Command | Result |
| --- | --- | --- |
| Go Core, Ledger & Platform | `go test -count=1 ./hydroledger/... ./ledger/... ./platform/...` | **PASS** (16 packages with tests pass; `buildings` & `verification` have no standalone test files yet) |
| React / Vite Dashboard | `cd dashboard && npm test -- --run` | **PASS** (5 files, 26 tests) |
| Python Simulation | `python -m unittest discover -s sim/tests -t . -v` | **PASS** (70 tests) |

## 2. Existing Implementation Inventory & Gap Analysis
1. **Rainwater Verification Core (`hydroledger/verifier/`, `identity/`, `spatial/`)**:
   - *Verified*: Ed25519 envelope verification, replay protection, H3 res-9 indexing, radar physical bound, median/MAD peer z-score, 3-state decisions, escrow TTL & neighbor corroboration.
   - *Gaps*: `service.go` trusts device-supplied `RadarMM` (`telemetry.RadarMM`) with no server-controlled independent rainfall ingestion; no device reputation model; no rain-onset-aware adaptive comparison; no measurement uncertainty propagation; neighbor corroboration does not check device owner/org diversity.
2. **Audit Ledger (`ledger/`, `service/repository.go`)**:
   - *Verified*: SHA-256 hash-chained `audit_ledger_entry` and `audit_ledger_checkpoint` schema.
   - *Gaps*: No server-side `POST /api/v1/ledger/verify` endpoint; no external/storage witness adapter; no KMS/HSM signing abstraction.
3. **Sensors, Tanks & Water Quality (`platform/sensors`, `platform/tanks`, `platform/sources`)**:
   - *Verified*: 6-state health classification, rectangular/cylindrical/custom-table tank geometry, borewell cumulative delta, tanker discrepancy check.
   - *Gaps*: No automated sensor anomaly diagnosis (stuck readings, sudden jumps, impossible rate of change); no water-quality evidence model (`pH`, turbidity, conductivity, temperature, lab vs sensor-screened); no tank dead storage/inlet/outlet/pump constraints.
4. **Water Accounting & WIS (`platform/accounting`, `platform/wis`, `platform/api`)**:
   - *Verified*: Fixed-point $S_{\text{opening}} + I = S_{\text{closing}} + O + D$, internal transfer exclusion, 7-component WIS with `INSUFFICIENT_DATA` gating.
   - *Gaps*: **Hardcoded `VerifiedFraction = 1.0`** in `platform/api/phase2_handlers.go` and `platform/twin/twin.go`! Needs actual calculation from accepted/eligible vs total evidence. Needs explicit unified evidence lineage links (`Device -> Measurement -> Verification -> Account -> Surplus -> Credit/Transfer`).
5. **Credits, Bank & Allocation (`platform/credits`, `platform/bank`, `platform/allocation`, `alloc/`)**:
   - *Verified*: Separate hash-chained credit ledger, anti-double-spend, reserve-aware surplus discovery, separate tanker & hydraulic overflow models, manual approval.
   - *Gaps*: No formal dispute state on credits; no recipient acknowledgment step on bank transfers; Python `alloc/model.py` not bridged to Go allocation contract.
6. **Digital Twin & ML (`platform/twin`, `citysim/`, `sim/`)**:
   - *Verified*: 20 scenarios (including 4 combined cases), hidden ground truth isolation, confusion-matrix evaluator, 3D Simulation Studio (`cmd/sim3d`).
   - *Gaps*: Needs full 30-scenario coverage (including radar spoofing, stuck sensor, pump failure, double-counting, credit double-spend, ledger tampering, concurrent ingestion); no optional ML advisory subsystem (Isolation Forest / demand forecast / drift / leakage-risk advisory).
7. **Persistence, Security & Operations (`platform/api/store.go`, `service/service.go`, `migrations/`)**:
   - *Gaps*: `platform/api/Store` relies heavily on process-local maps for Phase 1/2 entities when `DB` is attached; needs migration `007` for rainfall providers, reputation, water quality, witness checkpoints, and credit disputes; missing `/readyz`, `/metrics`, request IDs, and rate limiting.
