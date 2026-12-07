# Known Limitations (`docs/KNOWN_LIMITATIONS.md`)

1. **External Data Providers**: Live IMD/Open-Meteo radar credentials and physical rain-gauge hardware are external dependencies; `platform/rainfall` implements the provider interface and returns `UNAVAILABLE` rather than fabricating observations when unconfigured.
2. **Sybil Resistance**: Organizational diversity checks (`platform/reputation`) reduce single-owner collusion risk but do not provide complete Sybil resistance without hardware attestation.
3. **Database Persistence Scope**: `migrations/001`–`007` define the complete PostgreSQL/PostGIS schema; `platform/api/Store` persists core org/building/device records to PostgreSQL when `DB != nil` and maintains fast in-memory state for unit/API testing when `DB == nil`.
4. **KMS Custody**: `witness.LocalDevSigner` is for development/testing; production requires a managed KMS/HSM implementation of `witness.KMSSigner`.
5. **Host Race Detector & NetworkX**: Windows host without `gcc` cannot run `go test -race` (`CGO_ENABLED=0`), and host Python 3.12 lacks `networkx` (run `alloc/test_alloc.py` in Docker Python).
6. **Legal & Field Status**: Water credits are simulated incentive points/rebates, WIS is not government-certified, and simulation results are not field-validated water savings.
