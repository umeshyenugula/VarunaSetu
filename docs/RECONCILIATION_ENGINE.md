# Reconciliation Engine (`platform/accounting` & `platform/tanks`)

The reconciliation engine is deterministic and uses fixed-point `0.0001`-litre (`int64`) arithmetic in `platform/accounting/accounting.go` (`Reconcile`) to avoid floating-point accumulation drift.

## Period Windows
- `hourly`, `daily`, and `monthly` reconciliation windows (`POST /api/v1/buildings/{building_id}/reconciliation`).

## Tank Geometry Calibration (`platform/tanks/tanks.go`)
Tank storage is computed from physical level readings (`level_m`) using:
- `rectangular`: $V = h \cdot L \cdot W$
- `cylindrical_vertical`: $V = \pi r^2 h$
- `cylindrical_horizontal`: $V = \left(r^2 \arccos\left(\frac{r-h}{r}\right) - (r-h)\sqrt{2rh - h^2}\right) L$ (non-linear with height)
- `custom_table`: Piecewise linear interpolation over calibrated `(level_m, volume_litres)` points.

Overflow above physical capacity is tracked separately in `overflow_litres`.
