# Urban Water Digital Twin (`platform/twin` & `citysim`)

VarunaSetu's Urban Water Digital Twin (`platform/twin/twin.go`) extends the `citysim` virtual Hyderabad concept to multi-source building water states:
- **Virtual Fleet**: 14 buildings across H3 resolution-9 cells in Hyderabad with municipal availability, borewell backup, tanker deliveries, rainwater harvesting, tank storage, and consumption profiles.
- **Simulation Clock**: Independent from wall-clock time (`Start`, `Pause`, `Resume`, `Stop`, `Step`, deterministic `Seed`, `SpeedFactor`).
- **Real Pipeline**: Each simulation step routes reported telemetry through `platform/verification`, `hydroledger/verifier`, and `platform/accounting` while recording hidden `GroundTruthRecord` entries separately.
