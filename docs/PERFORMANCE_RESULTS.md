# Performance & Reliability Results (`docs/PERFORMANCE_RESULTS.md`)

## Measured Benchmarks (2026-12-07, Windows Host, Go 1.25 / `CGO_ENABLED=0`)
- **Synthetic Telemetry Verification (`TestScaleSyntheticThroughput100k`)**:
  - **100,000** synthetic telemetry events across **100** virtual devices evaluated by `verifier.Verifier.Evaluate` in **273.0 ms** (**366,292 events/sec**).
- **End-to-End HTTP Acceptance & Phase 2 Workflows (`platform/api`)**:
  - `TestEndToEndAcceptanceSuite` (14 workflows): **0.01s**
  - `TestPhase2EndToEndWorkflows` (Workflows A–E): **0.00s**
  - `TestHardeningEndpointsAndSecurity`: **0.01s**

*Note*: These are in-process / unit-level benchmark measurements, not assumed production database-backed throughput limits.
