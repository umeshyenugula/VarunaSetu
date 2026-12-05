# Verifiable Water Credit Ledger (`platform/credits`)

The Water Credit Ledger is **strictly separate** from the telemetry verification audit ledger (`ledger/`).

- **Append-Only SHA-256 Hash Chain**: Every `ISSUE`, `TRANSFER`, `REDEEM`, and `REVERSAL` transaction is chained via `PrevHash` and `TxHash` (`GET /api/v1/credits/ledger/verify`).
- **Eligibility Enforcement**: Rejects quarantined or unverified evidence, internal tank transfers, water-quality non-compliance, and duplicate `evidence_ref` issuance.
- **Anti-Double-Spending**: Only `FINALIZED` balances can be transferred or redeemed; reversals append compensating entries without mutating history.
- **Disclaimer**: Credits represent simulated incentive points / municipal rebate units for decision-support only, not legally recognized water rights or financial securities.
