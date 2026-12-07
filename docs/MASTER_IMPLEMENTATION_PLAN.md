# VarunaSetu Master Implementation Plan

1. **P0 — Verification Engine Hardening**:
   - `platform/rainfall`: Server-controlled independent rainfall ingestion (`RainfallProvider` interface, manual trusted station adapter, simulated CitySim adapter, explicit statuses `VERIFIED | PARTIAL | STALE | UNAVAILABLE | SIMULATED | UNVERIFIED`).
   - `platform/reputation`: Deterministic bounded device reputation + collusion-resistant diversity checks (distinct org/owner quorum) + rain-onset-aware trend detection.
   - `platform/uncertainty`: Measurement uncertainty propagation (nominal, abs/rel error, confidence interval) across rainfall, runoff, flow, tanks, and accounting.
2. **P1 — Identity, RBAC, Audit Witness & KMS**:
   - Extend `platform/api` & `platform/sensors` with key rotation, device replacement, suspension, and strict building-manager ownership checks.
   - `platform/witness`: Witness interface (`LocalDevWitness`, `PersistentWitness`, `RemoteHTTPWitness`), `KMSSigner` interface, server-side `POST /api/v1/ledger/verify` & checkpoint publication.
3. **P2 — Sensor Anomaly Diagnosis, Water Quality & WIS Fix**:
   - Extend `platform/sensors` with stuck-reading, sudden-jump, out-of-range, and impossible-rate-of-change diagnosis.
   - `platform/quality`: Water quality evidence (`pH`, turbidity, conductivity, temperature, lab-confirmed vs sensor-screened) integrated into Bank & Allocation.
   - Fix hardcoded `VerifiedFraction = 1.0` in `platform/api/phase2_handlers.go` and `platform/twin/twin.go` to compute actual accepted/reconciled evidence ratio.
   - Extend `platform/credits` with `Dispute` / `ResolveDispute` and `platform/bank` with `RecipientAcknowledge`.
4. **P3 — Optional ML Advisory & 30-Scenario Digital Twin**:
   - `ml/advisory.py`: Optional advisory models (Isolation Forest / z-score anomaly, demand forecasting, drift, leakage-risk) with deterministic seeds and `advisory: true` labeling.
   - Expand `platform/twin/scenarios.go` to 30+ scenarios + KPI framework (`GET /api/v1/kpis`).
5. **P4 — Database Migration 007, Operations, Benchmarks & Documentation**:
   - `migrations/007_hardening_and_witness.sql` (+ down script).
   - Request ID middleware, rate limiter, `/readyz`, `/metrics`.
   - Comprehensive Go, Python, React, Security, and Benchmark tests (`100` to `100,000` events) + all required documentation deliverables.
