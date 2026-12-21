"""Stage 4a & 4b: HydroSheaf Cellular Sheaf Cohomology & Spectrally-Conditioned Conformal Gate."""
import math
from typing import Any, Dict, List, Tuple


def compute_sheaf_coboundary(
    claims: Dict[str, float],
    scale_factors: Dict[str, float],
    edges: List[Tuple[str, str]],
    tau_sheaf: float = 25.0,
) -> Dict[str, Any]:
    """
    Cellular sheaf (G_H3, F): physics-initialized restriction maps scale each cell's
    claim by catchment/imperviousness factor before measuring cross-edge coboundary
    disagreement (delta x)_e = F_{v<=e} x_v - F_{u<=e} x_u.
    """
    edge_residuals = []
    node_energy: Dict[str, float] = {k: 0.0 for k in claims}
    total_energy = 0.0

    for u, v in edges:
        fu = scale_factors.get(u, 1.0)
        fv = scale_factors.get(v, 1.0)
        xu = claims.get(u, 0.0)
        xv = claims.get(v, 0.0)
        delta_e = (fv * xv) - (fu * xu)
        e2 = delta_e * delta_e
        total_energy += e2
        node_energy[u] = node_energy.get(u, 0.0) + e2
        node_energy[v] = node_energy.get(v, 0.0) + e2
        edge_residuals.append({
            "u": u,
            "v": v,
            "fu": round(fu, 4),
            "fv": round(fv, 4),
            "xu": round(xu, 4),
            "xv": round(xv, 4),
            "delta_e": round(delta_e, 6),
            "energy": round(e2, 6),
        })

    flagged_nodes = [nid for nid, en in sorted(node_energy.items()) if en > tau_sheaf]
    return {
        "artifact": "sheaf_coboundary.json",
        "dirichlet_energy": round(total_energy, 6),
        "tau_sheaf": tau_sheaf,
        "node_energy": {k: round(v, 6) for k, v in node_energy.items()},
        "flagged_nodes": flagged_nodes,
        "edge_residuals": edge_residuals,
    }


def spectral_conformal_gate(
    residuals: List[float],
    weights: List[float],
    current_residual: float,
    sheaf_flagged: bool,
    alpha: float = 0.1,
    n_min: float = 5.0,
) -> Dict[str, Any]:
    """
    Spectrally-Conditioned Conformal Three-Way Decision Gate:
    n_eff(t) = 1 / sum(w_{t,k}^2). Issues ACCEPT, CERTIFIED_ABSTAIN, or REJECT.
    """
    w_sum = sum(max(0.0, w) for w in weights) or 1.0
    norm_w = [max(0.0, w) / w_sum for w in weights]
    n_eff = 1.0 / max(1e-9, sum(w * w for w in norm_w))

    paired = sorted(zip([abs(r) for r in residuals], norm_w), key=lambda x: x[0])
    cum = 0.0
    q_hat = paired[-1][0] if paired else 0.0
    target = 1.0 - alpha
    for val, w in paired:
        cum += w
        if cum >= target:
            q_hat = val
            break

    abs_cur = abs(current_residual)
    p_val = sum(w for val, w in paired if val >= abs_cur)

    if n_eff < n_min:
        verdict = "CERTIFIED_ABSTAIN"
    elif abs_cur <= q_hat and not sheaf_flagged:
        verdict = "ACCEPT"
    elif sheaf_flagged and p_val < alpha * 0.5:
        verdict = "REJECT"
    else:
        verdict = "QUARANTINE"

    return {
        "artifact": "conformal_audit.json",
        "alpha": alpha,
        "n_min": n_min,
        "n_eff": round(n_eff, 4),
        "q_hat": round(q_hat, 4),
        "current_residual": round(abs_cur, 4),
        "p_value": round(p_val, 4),
        "empirical_coverage_target": round(1.0 - alpha, 4),
        "verdict": verdict,
    }
