# Real-World Scenario Library (`platform/twin/scenarios.go`)

1. `municipal_interruption`: Municipal supply drops sharply; buildings shift to borewells and tankers while storage responds to demand.
2. `tanker_discrepancy`: Claimed delivery exceeds receiving meter / tank-level delta, triggering `DISCREPANCY_DETECTED` / `QUARANTINE`.
3. `rwh_underperformance`: Rainfall occurs, but measured roof collection falls below calibrated runoff expectations.
4. `storage_reconciliation_failure`: Unexpected storage drop relative to inflows and outflows surfaces unexplained accounting differences.
5. `sensor_failure`: Injects sensor drift, missing readings, stale timestamps, and invalid signatures.
6. `isolated_cloudburst`: Localised heavy rainfall hits a single cell; verifies that genuine isolated events are not blindly rejected.
7. `city_water_stress`: Widespread municipal reduction increases borewell/tanker dependency and draws down storage.
8. `coordinated_manipulation`: Neighbouring devices submit mutually consistent false claims; documents spatial consensus limits.
9. `network_outage_recovery`: Devices buffer during connectivity loss and reconnect, testing ordering, idempotency, and replay protection.
10. `combined_monsoon_disruption`: Heavy rainfall combined with variable RWH performance, tanker dependence, and sensor outages.
