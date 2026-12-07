"""
VarunaSetu Optional ML Advisory Subsystem (ml/advisory.py)

All outputs are strictly ADVISORY (`advisory: True`) and are NEVER placed inside
the deterministic verification critical path or used to auto-approve water credits.
"""

from dataclasses import dataclass, asdict
import math
import statistics
from typing import List, Dict, Any

FEATURE_VERSION = "feat-v1.0"
DISCLAIMER = "Advisory ML signal only; does not replace deterministic physical verification or auto-approve credits."


@dataclass
class AdvisoryResult:
    model_name: str
    model_version: str
    feature_version: str
    advisory: bool
    score: float
    flagged: bool
    confidence: float
    explanation: str
    disclaimer: str = DISCLAIMER

    def to_dict(self) -> Dict[str, Any]:
        return asdict(self)


def detect_multivariate_anomaly(
    history: List[List[float]],
    current: List[float],
    z_threshold: float = 3.0,
) -> AdvisoryResult:
    """Model A: Robust multivariate anomaly detector using median/MAD per feature."""
    if len(history) < 4 or len(current) == 0:
        return AdvisoryResult("multivariate_anomaly", "ml-anom-v1.0", FEATURE_VERSION, True, 0.0, False, 0.0, "Insufficient history (<4 samples) for multivariate baseline.")

    max_z = 0.0
    worst_idx = 0
    for j in range(len(current)):
        col = [row[j] for row in history if j < len(row)]
        med = statistics.median(col)
        devs = [abs(x - med) for x in col]
        mad = statistics.median(devs) if devs else 0.0
        scale = max(mad * 1.4826, 1.0)
        z = abs(current[j] - med) / scale
        if z > max_z:
            max_z = z
            worst_idx = j

    flagged = max_z > z_threshold
    conf = min(1.0, len(history) / 20.0)
    return AdvisoryResult(
        model_name="multivariate_anomaly",
        model_version="ml-anom-v1.0",
        feature_version=FEATURE_VERSION,
        advisory=True,
        score=round(max_z, 4),
        flagged=flagged,
        confidence=round(conf, 4),
        explanation=f"Max robust z-score {max_z:.2f} on feature[{worst_idx}] (threshold {z_threshold}).",
    )


def forecast_demand(
    daily_series: List[float],
    occupancy: int = 0,
    horizon_days: int = 1,
) -> AdvisoryResult:
    """Model B: Deterministic moving-average + occupancy-bounded demand forecast."""
    if not daily_series:
        est = max(0.0, occupancy * 135.0)
        return AdvisoryResult("demand_forecast", "ml-demand-v1.0", FEATURE_VERSION, True, round(est, 2), False, 0.2, "Occupancy-based prior only (no historical series).")

    window = daily_series[-7:]
    mean_d = sum(window) / len(window)
    forecast = mean_d * max(1, horizon_days)
    conf = min(0.95, len(daily_series) / 14.0)
    return AdvisoryResult(
        model_name="demand_forecast",
        model_version="ml-demand-v1.0",
        feature_version=FEATURE_VERSION,
        advisory=True,
        score=round(forecast, 2),
        flagged=False,
        confidence=round(conf, 4),
        explanation=f"7-day trailing mean {mean_d:.1f} L/day projected over {horizon_days} day(s).",
    )


def detect_sensor_drift(residuals: List[float], slope_threshold: float = 0.05) -> AdvisoryResult:
    """Model C: Linear trend slope over calibration residuals."""
    n = len(residuals)
    if n < 4:
        return AdvisoryResult("sensor_drift", "ml-drift-v1.0", FEATURE_VERSION, True, 0.0, False, 0.0, "Insufficient residual samples (<4).")
    mean_x = (n - 1) / 2.0
    mean_y = sum(residuals) / n
    num = sum((i - mean_x) * (residuals[i] - mean_y) for i in range(n))
    den = sum((i - mean_x) ** 2 for i in range(n)) or 1.0
    slope = num / den
    flagged = abs(slope) > slope_threshold
    return AdvisoryResult(
        model_name="sensor_drift",
        model_version="ml-drift-v1.0",
        feature_version=FEATURE_VERSION,
        advisory=True,
        score=round(slope, 4),
        flagged=flagged,
        confidence=round(min(1.0, n / 12.0), 4),
        explanation=f"Residual trend slope {slope:.4f} (threshold {slope_threshold}).",
    )


def assess_leakage_risk(unexplained_diffs_l: List[float], threshold_l: float = 300.0) -> AdvisoryResult:
    """Model D: Persistent positive unexplained residual advisory (never auto-labels leakage)."""
    if len(unexplained_diffs_l) < 3:
        return AdvisoryResult("leakage_risk", "ml-leak-v1.0", FEATURE_VERSION, True, 0.0, False, 0.0, "Insufficient accounting periods (<3).")
    recent = unexplained_diffs_l[-5:]
    pos_count = sum(1 for d in recent if d > threshold_l)
    risk = pos_count / len(recent)
    flagged = pos_count >= 3
    return AdvisoryResult(
        model_name="leakage_risk",
        model_version="ml-leak-v1.0",
        feature_version=FEATURE_VERSION,
        advisory=True,
        score=round(risk, 4),
        flagged=flagged,
        confidence=round(min(1.0, len(unexplained_diffs_l) / 10.0), 4),
        explanation=f"{pos_count}/{len(recent)} recent periods exceeded {threshold_l} L unexplained residual; physical inspection recommended.",
    )
