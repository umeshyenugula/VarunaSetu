# Water Independence and Resilience Score (WIS) Methodology (`platform/wis`)

**Model Version:** `wis-v1.0` (configurable weights)  
**Scale:** `0–100`

## Components
1. **Verified Rainwater Contribution (0.22)**: $\min(100, (\text{RWH} / \text{TotalInflow}) / 0.50 \times 100)$.
2. **Storage Resilience (0.20)**: $\min(100, (\text{ClosingStorage} / \text{DailyDemand}) / 5.0 \times 100)$.
3. **Source Diversity (0.12)**: 1 active source = 25, 2 = 55, 3 = 80, 4 = 100.
4. **External Supply Independence (0.16)**: $(1 - (\text{Municipal} + \text{Tanker}) / \text{TotalInflow}) \times 100$.
5. **Groundwater Sustainability (0.12)**: $(1 - \text{Borewell} / \text{TotalInflow}) \times 100$ (multiplied by `0.7` if `groundwater_declining = true`). Groundwater dependence never improves WIS.
6. **Demand Resilience (0.08)**: 135 LPCD benchmark when occupancy is available, else storage-to-capacity ratio.
7. **Measurement Confidence (0.10)**: $\text{DataCompleteness} \times (0.5 + 0.5 \times \text{VerifiedFraction}) \times 100$.

## Missing-Data Gating
- `INSUFFICIENT_DATA` (`overall_score = 0`): `data_completeness < 0.4` or zero inflow & zero storage.
- `PARTIAL`: `0.4 <= data_completeness < 0.8`.
- `COMPLETE`: `data_completeness >= 0.8`.
