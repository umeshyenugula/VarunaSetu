from dataclasses import dataclass, asdict
import math
import statistics
from typing import Any, Dict, List, Optional, Tuple

FEATURE_VERSION = "ml-feat-v1.0"
ML_DISCLAIMER = (
    "Advisory ML prediction only. Never certifies water safety, never replaces physical verification, "
    "and never directly issues, transfers, redeems, or authorizes water credits."
)


@dataclass
class ModelMeta:
    model_id: str
    model_name: str
    version: str
    feature_version: str
    status: str = "ACTIVE"
    drift_status: str = "NOMINAL"
    advisory_only: bool = True


@dataclass
class Prediction:
    model_id: str
    version: str
    data_class: str
    horizon: str
    value: Optional[float]
    lower_95: Optional[float]
    upper_95: Optional[float]
    confidence: float
    flagged: bool
    status: str
    explanation: str
    advisory_only: bool = True
    disclaimer: str = ML_DISCLAIMER

    def to_dict(self) -> Dict[str, Any]:
        return asdict(self)


def _std(vals: List[float]) -> float:
    if len(vals) < 2:
        return 0.0
    m = sum(vals) / len(vals)
    return math.sqrt(sum((x - m) ** 2 for x in vals) / (len(vals) - 1))


def evaluate_regression_split(series: List[float], train_ratio: float = 0.7) -> Dict[str, float]:
    """Time-series train/test split evaluation for forecasting models."""
    if len(series) < 6:
        return {"mae": 0.0, "rmse": 0.0, "samples": len(series)}
    split = max(3, min(len(series) - 2, int(len(series) * train_ratio)))
    train = series[:split]
    test = series[split:]
    preds = []
    hist = list(train)
    for actual in test:
        p = sum(hist[-4:]) / min(4, len(hist))
        preds.append(p)
        hist.append(actual)
    errs = [abs(a - p) for a, p in zip(test, preds)]
    mae = sum(errs) / len(errs)
    rmse = math.sqrt(sum(e * e for e in errs) / len(errs))
    return {"mae": round(mae, 4), "rmse": round(rmse, 4), "samples": len(test)}


def evaluate_classification(y_true: List[bool], y_pred: List[bool]) -> Dict[str, float]:
    tp = sum(1 for t, p in zip(y_true, y_pred) if t and p)
    tn = sum(1 for t, p in zip(y_true, y_pred) if not t and not p)
    fp = sum(1 for t, p in zip(y_true, y_pred) if not t and p)
    fn = sum(1 for t, p in zip(y_true, y_pred) if t and not p)
    prec = tp / (tp + fp) if (tp + fp) else 0.0
    rec = tp / (tp + fn) if (tp + fn) else 0.0
    f1 = (2 * prec * rec / (prec + rec)) if (prec + rec) else 0.0
    return {"tp": tp, "tn": tn, "fp": fp, "fn": fn, "precision": round(prec, 4), "recall": round(rec, 4), "f1": round(f1, 4)}


def forecast_rainfall_horizons(hourly_mm: List[float], horizons: Tuple[int, ...] = (1, 3, 6, 12, 24)) -> List[Prediction]:
    """1. Rainfall Forecasting across 1, 3, 6, 12, and 24-hour horizons."""
    if len(hourly_mm) < 4:
        return [
            Prediction("ml-rain-v1", "1.0", "UNAVAILABLE", f"{h}h", None, None, None, 0.0, False, "INSUFFICIENT_DATA", "Need >= 4 hourly observations for rainfall horizon forecast.")
            for h in horizons
        ]
    recent = hourly_mm[-6:]
    mean_r = sum(recent) / len(recent)
    s = max(0.2, _std(recent))
    trend = (recent[-1] - recent[0]) / max(1, len(recent) - 1)
    out = []
    for h in horizons:
        if h > 12 and len(hourly_mm) < 12:
            out.append(Prediction("ml-rain-v1", "1.0", "UNAVAILABLE", f"{h}h", None, None, None, 0.0, False, "INSUFFICIENT_DATA", f"Horizon {h}h requires >= 12 hourly samples."))
            continue
        decay = math.exp(-0.08 * h)
        pred = max(0.0, (mean_r + trend * min(h, 3) * 0.5) * decay * h)
        err = 1.96 * s * math.sqrt(h)
        out.append(Prediction(
            "ml-rain-v1", "1.0", "FORECAST", f"{h}h",
            round(pred, 2), round(max(0.0, pred - err), 2), round(pred + err, 2),
            round(max(0.25, 0.9 * decay), 4), False, "OK",
            f"Exponentially damped recent trend over {h}h horizon."
        ))
    return out


def forecast_demand_horizons(daily_litres: List[float], occupancy: int = 0) -> Dict[str, Prediction]:
    """2. Water Demand Forecasting (daily and weekly)."""
    if len(daily_litres) < 3:
        prior = occupancy * 135.0 if occupancy > 0 else None
        dc = "ESTIMATED" if prior is not None else "UNAVAILABLE"
        return {
            "daily": Prediction("ml-demand-v1", "1.0", dc, "1d", prior, None, None, 0.25 if prior else 0.0, False, "PARTIAL" if prior else "INSUFFICIENT_DATA", "Insufficient history; occupancy prior used only if known."),
            "weekly": Prediction("ml-demand-v1", "1.0", dc, "7d", prior * 7 if prior else None, None, None, 0.2 if prior else 0.0, False, "PARTIAL" if prior else "INSUFFICIENT_DATA", "Insufficient history for 7-day forecast."),
        }
    w = daily_litres[-7:]
    m = sum(w) / len(w)
    s = max(50.0, _std(w))
    return {
        "daily": Prediction("ml-demand-v1", "1.0", "FORECAST", "1d", round(m, 1), round(max(0.0, m - 1.96 * s), 1), round(m + 1.96 * s, 1), 0.82, False, "OK", "7-day trailing demand mean with 95% CI."),
        "weekly": Prediction("ml-demand-v1", "1.0", "FORECAST", "7d", round(m * 7, 1), round(max(0.0, m * 7 - 1.96 * s * math.sqrt(7)), 1), round(m * 7 + 1.96 * s * math.sqrt(7), 1), 0.74, False, "OK", "7-day cumulative demand projection."),
    }


def detect_leakage_anomaly(history: List[List[float]], current: List[float], z_thresh: float = 3.0) -> Prediction:
    """3. Leakage & Water Balance Multivariate Anomaly Detection."""
    if len(history) < 4:
        return Prediction("ml-leak-anom-v1", "1.0", "UNAVAILABLE", "instant", None, None, None, 0.0, False, "INSUFFICIENT_DATA", "Need >= 4 baseline vectors.")
    max_z = 0.0
    for j in range(len(current)):
        col = [r[j] for r in history if j < len(r)]
        med = statistics.median(col)
        mad = statistics.median([abs(x - med) for x in col])
        z = abs(current[j] - med) / max(1.4826 * mad, 1.0)
        if z > max_z:
            max_z = z
    flagged = max_z > z_thresh
    return Prediction("ml-leak-anom-v1", "1.0", "ESTIMATED", "instant", round(max_z, 3), None, None, 0.85, flagged, "OK", f"Max robust z-score={max_z:.2f}; anomaly does not prove leakage without physical check.")


def assess_sensor_health_ml(series: List[float], cal_expired: bool = False) -> Prediction:
    """4. Sensor Health Intelligence (flatline, spikes, missing, drift)."""
    if not series:
        return Prediction("ml-sensor-v1", "1.0", "UNAVAILABLE", "instant", 0.0, None, None, 1.0, True, "MISSING_DATA", "No sensor readings available.")
    issues = []
    if cal_expired:
        issues.append("calibration_expired")
    if len(series) >= 4 and all(abs(x - series[0]) < 1e-6 for x in series) and series[0] > 0:
        issues.append("flatline")
    for i in range(1, len(series)):
        if abs(series[i] - series[i - 1]) > max(50.0, abs(series[i - 1]) * 0.8):
            issues.append("spike")
            break
    flagged = len(issues) > 0
    return Prediction("ml-sensor-v1", "1.0", "ESTIMATED", "instant", float(len(issues)), None, None, 0.88, flagged, "OK", "Detected: " + (", ".join(issues) if issues else "nominal"))


def detect_water_quality_anomaly(ph: float, tds: float, turbidity: float, conductivity: float, temp_c: float) -> Prediction:
    """5. Water Quality Anomaly Detection. NEVER certifies water safety."""
    flags = []
    if ph < 6.5 or ph > 8.5:
        flags.append("ph_out_of_bounds")
    if tds > 500 or conductivity > 1000:
        flags.append("high_tds_conductivity")
    if turbidity > 5.0:
        flags.append("high_turbidity")
    if temp_c < 5.0 or temp_c > 40.0:
        flags.append("temp_outlier")
    return Prediction(
        "ml-wq-v1", "1.0", "ESTIMATED", "instant", float(len(flags)), None, None, 0.8, len(flags) > 0, "OK",
        "Advisory screening only (cannot certify potability): " + (", ".join(flags) if flags else "within screening bounds"),
    )


def predict_shortage(daily_demand_l: float, available_storage_l: float, expected_supply_l: float, forecast_rwh_l: float) -> Prediction:
    """6. Water Shortage Probability Prediction."""
    if daily_demand_l <= 0:
        return Prediction("ml-shortage-v1", "1.0", "UNAVAILABLE", "24h", None, None, None, 0.0, False, "INSUFFICIENT_DATA", "Daily demand must be positive.")
    available = max(0.0, available_storage_l) + max(0.0, expected_supply_l) + max(0.0, forecast_rwh_l)
    ratio = available / daily_demand_l
    prob = 1.0 / (1.0 + math.exp((ratio - 1.2) * 3.0))
    return Prediction("ml-shortage-v1", "1.0", "FORECAST", "24h", round(prob, 4), None, None, 0.8, prob >= 0.5, "OK", f"Supply-to-demand coverage ratio={ratio:.2f}; shortage probability={prob:.2%}.")


def predict_rooftop_harvesting(forecast_rain_mm: float, roof_area_m2: float, runoff_coeff: float, observed_rwh_l: Optional[float] = None) -> Prediction:
    """7. Rooftop Harvesting Prediction & Low-Efficiency Flagging."""
    potential = max(0.0, forecast_rain_mm * roof_area_m2 * runoff_coeff)
    flagged = False
    note = f"Expected harvesting potential {potential:.1f} L."
    if observed_rwh_l is not None and potential > 100.0:
        eff = observed_rwh_l / potential
        if eff < 0.55:
            flagged = True
            note += f" Low collection efficiency ({eff:.0%}) flagged for inspection."
    return Prediction("ml-rwh-v1", "1.0", "FORECAST", "24h", round(potential, 2), round(potential * 0.85, 2), round(potential * 1.15, 2), 0.85, flagged, "OK", note)


def prepare_allocation_summary(supply_l: float, demand_l: float, capacity_l: float) -> Dict[str, Any]:
    """8. Water Allocation Optimization Contract Summary."""
    allocatable = min(max(0.0, supply_l), max(0.0, demand_l), max(0.0, capacity_l))
    unmet = max(0.0, demand_l - allocatable)
    return {"model_id": "ml-alloc-bridge-v1", "advisory_only": True, "allocatable_litres": round(allocatable, 2), "unmet_demand_litres": round(unmet, 2)}


def forecast_groundwater_trend(levels_m: List[float]) -> Prediction:
    """9. Groundwater Intelligence (requires >= 6 time-series observations)."""
    if len(levels_m) < 6:
        return Prediction("ml-gw-v1", "1.0", "UNAVAILABLE", "30d", None, None, None, 0.0, False, "INSUFFICIENT_DATA", "Groundwater trend forecast requires >= 6 time-series observations.")
    n = len(levels_m)
    mx = (n - 1) / 2.0
    my = sum(levels_m) / n
    slope = sum((i - mx) * (levels_m[i] - my) for i in range(n)) / (sum((i - mx) ** 2 for i in range(n)) or 1.0)
    next_val = levels_m[-1] + slope
    return Prediction("ml-gw-v1", "1.0", "FORECAST", "next_period", round(next_val, 3), round(next_val - 0.5, 3), round(next_val + 0.5, 3), 0.72, slope > 0.2, "OK", f"Depth-to-water trend slope={slope:.3f} m/period.")


MODEL_REGISTRY: List[ModelMeta] = [
    ModelMeta("ml-rain-v1", "Rainfall Horizon Forecaster (1h-24h)", "1.0", FEATURE_VERSION),
    ModelMeta("ml-demand-v1", "Water Demand Forecaster (Daily/Weekly)", "1.0", FEATURE_VERSION),
    ModelMeta("ml-leak-anom-v1", "Multivariate Leakage & Balance Anomaly", "1.0", FEATURE_VERSION),
    ModelMeta("ml-sensor-v1", "Sensor Health Intelligence", "1.0", FEATURE_VERSION),
    ModelMeta("ml-wq-v1", "Water Quality Anomaly Screening", "1.0", FEATURE_VERSION),
    ModelMeta("ml-shortage-v1", "Supply Shortage Risk Predictor", "1.0", FEATURE_VERSION),
    ModelMeta("ml-rwh-v1", "Rooftop Harvesting Efficiency Predictor", "1.0", FEATURE_VERSION),
    ModelMeta("ml-alloc-bridge-v1", "Allocation Optimization Bridge", "1.0", FEATURE_VERSION),
    ModelMeta("ml-gw-v1", "Groundwater Trend Forecaster", "1.0", FEATURE_VERSION),
]
