# Optional ML Advisory Methodology (`ml/advisory.py`)

VarunaSetu treats machine learning strictly as an **advisory** layer (`advisory: true`). ML models are **never** placed in the deterministic verification critical path and **never** auto-approve water-credit transactions.

## Models (`feat-v1.0`)
1. **Model A — Multivariate Anomaly (`ml-anom-v1.0`)**: Robust median/MAD z-score across `[inflow, storage, consumption, residual]`.
2. **Model B — Demand Forecast (`ml-demand-v1.0`)**: 7-day trailing moving average with occupancy prior fallback (`135 LPCD`).
3. **Model C — Sensor Drift (`ml-drift-v1.0`)**: Linear trend slope over calibration residuals.
4. **Model D — Leakage-Risk Advisory (`ml-leak-v1.0`)**: Counts persistent positive unexplained residuals; recommends physical inspection rather than auto-labeling leakage.
