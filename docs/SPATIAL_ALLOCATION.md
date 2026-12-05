# Spatial-Graph Water Allocation (`platform/allocation`)

VarunaSetu separates **Tanker Routing** from **Hydraulic Overflow Diversion**:

1. **Tanker Routing (`PlanTankerAllocation`)**:
   - Capacity-constrained, cost-ordered matching over directed road edges (`DistanceKM`, `TravelTimeMin`, `CostPerKL`, `TankerCapacityL`).
   - Enforces water quality compatibility, transfer permissions, and destination storage headroom.
   - Records rejected alternatives and reasons.
2. **Hydraulic Overflow Diversion (`PlanHydraulicOverflow`)**:
   - Separate feasibility check requiring `hydraulically_feasible = true`, positive elevation drop (`from.ElevationM > to.ElevationM` or `ElevationDropM > 0`), and `PipeCapacityLPH > 0`.
   - Geographic proximity alone is never treated as proof of flow.
   - Recharge-pit inlet volume is never claimed as verified aquifer recharge.

All allocation plans start as `PENDING_APPROVAL` and require manual operator approval (`POST /api/v1/allocation/plans/{id}/approve`).
