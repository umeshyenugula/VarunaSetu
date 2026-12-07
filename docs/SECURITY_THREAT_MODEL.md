# VarunaSetu Security Threat Model (`docs/SECURITY_THREAT_MODEL.md`)

## 1. Threats Addressed
- **Telemetry Forgery & Tampering**: Mitigated via canonical length-prefixed Ed25519 envelopes (`hydroledger/verifier/identity`).
- **Replay & Nonce Reuse**: Mitigated via timestamp freshness window (`300s`), per-device nonce tracking, and durable `(device_id, idempotency_key)` + `payload_hash` checks (`409 Conflict` on mismatch).
- **Compromised Device Keys**: Mitigated via `POST /api/v1/devices/{id}/revoke` and `POST /api/v1/devices/{id}/rotate-key` without deleting historical evidence.
- **Cross-Organisation Data Leakage**: Mitigated via `auth.Principal.CheckOrgAccess` and RBAC roles (`platform_admin`, `org_admin`, `building_manager`, `device_operator`, `auditor`, `read_only_authority`).
- **Ground Truth Leakage**: `simulation_ground_truth` is unexported from verifier APIs and restricted to `platform_admin` and `auditor` (`GET /api/v1/simulation/ground-truth`).
- **Credit Double-Spending & Duplicate Issuance**: Mitigated via `evidence_ref` uniqueness and `FINALIZED` balance checks (`platform/credits`).
- **Privileged Ledger Rewrites**: Mitigated relative to a trusted external checkpoint via `platform/witness` (`LocalDevWitness`, `PersistentStorageWitness`, `RemoteHTTPWitness`).

## 2. Remaining Vulnerabilities & Trust Assumptions
- **Sybil Attacks**: `reputation.CheckQuorumDiversity` reduces single-owner collusion risk but does not guarantee complete Sybil resistance without hardware attestation / physical inspection.
- **Key Custody**: Production deployments must replace `LocalDevSigner` with a managed KMS/HSM implementation of `witness.KMSSigner`.
- **Rate Limiting**: `api.NewRateLimiter` provides per-IP token-bucket protection in-process; internet-facing deployments should also enforce edge/gateway limits.
