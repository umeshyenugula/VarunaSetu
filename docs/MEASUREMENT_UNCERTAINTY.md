# Measurement Uncertainty & Calibration (`platform/uncertainty`)

Every physical measurement in VarunaSetu carries explicit uncertainty metadata:
- `Nominal`: reported or calibrated value.
- `AbsError`, `RelError`: absolute and relative error bounds (doubled automatically when `CalibrationStatus == CALIBRATION_EXPIRED`).
- `Lower95`, `Upper95`: 95% confidence interval ($\text{Nominal} \pm 1.96 \cdot \text{AbsError}$).

## Error Propagation
- **Sum / Accounting (`PropagateSum`)**: $\sigma_{\text{total}} = \sqrt{\sum_i \sigma_i^2}$.
- **Roof Runoff (`PropagateRunoff`)**: $\text{rel\_err}(R) = \sqrt{\text{rel\_err}(\text{rain})^2 + (\text{err}(C)/C)^2}$.
