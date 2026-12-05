# Extended Telemetry Verification (`hydroledger/verifier` & `platform/verification`)

## Preserved Rainwater Core
`hydroledger/verifier` remains the foundational rainwater verification engine:
- Ed25519 device identity, timestamp freshness, and durable nonce idempotency (`hydroledger/verifier/identity`, `service/service.go`).
- Radar-informed physical upper bound ($R_{\max} = 1.15 \cdot \text{radar} + 2.0\text{ mm}$) and H3 peer median/MAD consensus (`ACCEPT`, `PROVISIONAL_ESCROW`, `QUARANTINE`).
- SHA-256 hash-chained audit ledger (`ledger/`).

## Source-Specific Policies (`platform/verification/verification.go`)
`VerifySourceMeasurement` adds source-specific checks and emits structured `EvidenceRecord` entries:
- **Municipal**: Flags inflows during recorded supply interruptions (`MUNICIPAL_INFLOW_DURING_INTERRUPTION`).
- **Borewell**: Computes extraction from consecutive cumulative meter readings (`ComputeExtractionFromCumulative`); rejects backwards rollbacks. Does not claim aquifer recharge.
- **Tanker**: Separates `claimed_litres` from independent `measured_litres` or `tank_delta_litres` (`EvaluateTankerDelivery`). Receipt-only claims remain `UNVERIFIED` / `PROVISIONAL_ESCROW`.
- **Sensor Health (`platform/sensors`)**: Classifies devices into `HEALTHY`, `DEGRADED`, `OFFLINE`, `CALIBRATION_REQUIRED`, `REVOKED`, `UNKNOWN` without fabricating missing battery values.
