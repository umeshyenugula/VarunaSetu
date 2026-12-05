# Building Water Account (`platform/accounting`)

VarunaSetu models every building as a unified water account integrating **Municipal**, **Borewell/Groundwater**, **Water Tanker**, and **Rainwater Harvesting** inflows alongside calibrated **Storage Tanks**, **Consumption**, **Known Outflows**, **Measured Overflow**, and **Confirmed Losses**.

## Core Accounting Equation

$$S_{\text{opening}} + I = S_{\text{closing}} + O + D$$

- $S_{\text{opening}}$: Aggregate calibrated storage across building tanks at `period_start`.
- $I$: Total accepted external inflows (`municipal + borewell + tanker + rainwater`). Internal tank-to-tank transfers (`measurement_boundary = internal_transfer` or `transfer`) are excluded to prevent double counting.
- $S_{\text{closing}}$: Aggregate calibrated storage at `period_end`.
- $O$: `consumption + known_outflows + measured_overflow + confirmed_losses`.
- $D$: Unexplained accounting difference.

## Account Statuses
- `COMPLETE`: Opening/closing boundaries present, completeness $\ge 0.8$, no quarantined readings, $|D|$ within tolerance (`max(200 L, 8% of available)`).
- `PARTIAL`: Boundaries present, but provisional escrow readings exist or completeness $< 0.8$.
- `REVIEW_REQUIRED`: $|D|$ exceeds tolerance or quarantined telemetry is present.
- `INSUFFICIENT_EVIDENCE`: Missing opening or closing storage boundary reading.

Unexplained differences are never automatically labeled as leakage; confirmed losses, overflow, consumption, and unexplained differences remain strictly separate.
