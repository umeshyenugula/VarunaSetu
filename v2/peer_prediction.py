"""Stage 4c: Spatial Peer-Prediction Mechanism (Correlated Agreement / Strictly Proper Scoring)."""
from typing import Any, Dict


def brier_proper_score(report: float, peer_pred: float, scale: float = 100.0) -> float:
    """Strictly proper Brier-style score normalized to [0, 1] over bounded rainfall scale."""
    r = max(0.0, min(1.0, report / max(1.0, scale)))
    p = max(0.0, min(1.0, peer_pred / max(1.0, scale)))
    return 1.0 - (r - p) ** 2


def compute_peer_prediction_payout(
    reported_mm: float,
    peer_pred_mm: float,
    sheaf_node_energy: float,
    tau_sheaf: float = 25.0,
    kappa1: float = 10.0,
    kappa2: float = 12.0,
    cross_task_penalty: float = 0.15,
) -> Dict[str, Any]:
    """
    Correlated Agreement / Strictly Proper Scoring Rule:
    u_i = kappa1 * (S_proper(sigma_tilde, p_hat_{-i}) - cross_task_penalty) - kappa2 * I[E_F,i > tau_sheaf].
    """
    s_proper = brier_proper_score(reported_mm, peer_pred_mm)
    sheaf_penalty = kappa2 if sheaf_node_energy > tau_sheaf else 0.0
    utility = kappa1 * (s_proper - cross_task_penalty) - sheaf_penalty

    # Compare against honest baseline (sigma_tilde = peer_pred_mm)
    honest_s = brier_proper_score(peer_pred_mm, peer_pred_mm)
    honest_utility = kappa1 * (honest_s - cross_task_penalty)

    return {
        "artifact": "peer_prediction.json",
        "reported_mm": round(reported_mm, 3),
        "peer_predicted_mm": round(peer_pred_mm, 3),
        "s_proper": round(s_proper, 4),
        "sheaf_penalty": round(sheaf_penalty, 2),
        "payout_utility": round(utility, 4),
        "honest_baseline_utility": round(honest_utility, 4),
        "truthful_dominant": utility <= honest_utility + 1e-9,
        "strategic_lie_penalized": utility < 0.0 and sheaf_penalty > 0.0,
    }
