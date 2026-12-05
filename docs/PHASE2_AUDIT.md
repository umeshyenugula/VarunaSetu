# VarunaSetu Phase 2 Expansion Audit & Integration Plan

1. **Existing Implemented Capabilities**:
   - Rainwater telemetry verification (`hydroledger/verifier`, `identity`, `spatial`), SHA-256 audit ledger (`ledger/`), Go HTTP service (`service/`, `cmd/server/`), virtual Hyderabad (`citysim/`), and `/api/v1` Building-to-City platform (`platform/auth`, `buildings`, `sources`, `tanks`, `accounting`, `verification`, `sensors`, `twin`, `cityintel`, `api`).
   - React/Vite dashboard (`dashboard/`) with Story, Overview, Map, Readings, Escrows, Ledger, Buildings & Sources, Water Accounting, Sensor Health, Digital Twin, and City Intelligence.
2. **Partially Implemented Capabilities**:
   - `alloc/model.py` (standalone Python NetworkX min-cost flow prototype; not integrated with Go backend, no separate hydraulic overflow model, no approval workflow).
   - `platform/twin` has 10 scenarios; needs expansion to 14 scenarios with WIS, Allocation, and Credit integration.
3. **Missing Capabilities (Phase 2 Target)**:
   - Water Independence & Resilience Score (`platform/wis`).
   - Spatial-Graph Water Allocation Engine (`platform/allocation`) with separate Tanker Routing & Hydraulic Overflow Diversion + manual approval.
   - Verifiable Water Credit Ledger (`platform/credits`), strictly separate from telemetry `ledger/`.
   - Operational Rainwater Bank (`platform/bank`) connecting accounts, surplus/demand discovery, allocation, and credits.
   - Dashboard views for Rainwater Bank, Allocation Explorer, Water Credit Explorer, WIS breakdown, and interactive Digital Twin controls.
4. **Files/Modules to Extend**:
   - `migrations/006_rainwater_bank_and_wis.sql`
   - `platform/wis`, `platform/allocation`, `platform/credits`, `platform/bank`
   - `platform/twin`, `platform/api/store.go`, `platform/api/handler.go`
   - `dashboard/src/api/platformClient.ts`, `dashboard/src/App.tsx`, new dashboard pages.
5. **Integration Risks**:
   - Mixing telemetry audit ledger with credit ledger (mitigated by strict package/table separation).
   - Treating geographic proximity as hydraulic flow feasibility (mitigated by separate `HydraulicCheck` requiring elevation/gradient & pipe capacity).
   - Issuing credits without evidence or double-spending (mitigated by evidence-ref idempotency & double-entry balance checks).
6. **Implementation Sequence**:
   - Migration `006` -> `platform/wis` -> `platform/allocation` -> `platform/credits` -> `platform/bank` -> `platform/twin` expansion -> `/api/v1` handlers -> Dashboard UI -> End-to-End Workflows A–E -> Documentation.
