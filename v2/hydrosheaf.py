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


def jacobi_eigendecompose(mat: List[List[float]], max_iter: int = 80) -> Tuple[List[float], List[List[float]]]:
    """Pure-Python symmetric Jacobi eigendecomposition: returns (eigenvalues, eigenvectors U)."""
    n = len(mat)
    a = [row[:] for row in mat]
    u = [[1.0 if i == j else 0.0 for j in range(n)] for i in range(n)]
    for _ in range(max_iter):
        p, q, best = 0, 1, 0.0
        for i in range(n):
            for j in range(i + 1, n):
                if abs(a[i][j]) > best:
                    best = abs(a[i][j])
                    p, q = i, j
        if best < 1e-10 or n < 2:
            break
        if abs(a[p][p] - a[q][q]) < 1e-12:
            theta = math.pi / 4.0
        else:
            theta = 0.5 * math.atan2(2.0 * a[p][q], a[q][q] - a[p][p])
        c, s = math.cos(theta), math.sin(theta)
        app, aqq, apq = a[p][p], a[q][q], a[p][q]
        a[p][p] = c * c * app - 2.0 * s * c * apq + s * s * aqq
        a[q][q] = s * s * app + 2.0 * s * c * apq + c * c * aqq
        a[p][q] = a[q][p] = 0.0
        for r in range(n):
            if r != p and r != q:
                arp, arq = a[r][p], a[r][q]
                a[r][p] = a[p][r] = c * arp - s * arq
                a[r][q] = a[q][r] = s * arp + c * arq
        for r in range(n):
            urp, urq = u[r][p], u[r][q]
            u[r][p] = c * urp - s * urq
            u[r][q] = s * urp + c * urq
    evals = [round(max(0.0, a[i][i]), 8) for i in range(n)]
    return evals, u


def spectral_wavelet_filter(
    nodes: List[str],
    edges: List[Tuple[str, str]],
    residuals: List[float],
) -> Dict[str, Any]:
    """
    Normalized spatial graph Laplacian L_H3 = U Lambda U^T and spectral wavelet decomposition
    W_{s,t} = U g_s(Lambda) U^T r_t separating low-frequency regional weather trends from
    high-frequency localized residuals.
    """
    n = len(nodes)
    idx = {nid: i for i, nid in enumerate(nodes)}
    adj = [[0.0] * n for _ in range(n)]
    deg = [0.0] * n
    for u, v in edges:
        if u in idx and v in idx:
            iu, iv = idx[u], idx[v]
            adj[iu][iv] = 1.0
            adj[iv][iu] = 1.0
            deg[iu] += 1.0
            deg[iv] += 1.0

    lap = [[0.0] * n for _ in range(n)]
    for i in range(n):
        for j in range(n):
            if i == j:
                lap[i][j] = 1.0 if deg[i] > 0 else 0.0
            elif adj[i][j] > 0:
                lap[i][j] = -adj[i][j] / math.sqrt(deg[i] * deg[j])

    evals, u_mat = jacobi_eigendecompose(lap)
    # Project r_hat = U^T r
    r_hat = [sum(u_mat[i][k] * residuals[i] for i in range(n)) for k in range(n)]
    max_lam = max(evals) if evals else 1.0
    low_band = [0.0] * n
    high_band = [0.0] * n
    for i in range(n):
        for k in range(n):
            g_low = math.exp(-2.0 * evals[k] / max(1e-6, max_lam))
            g_high = 1.0 - g_low
            low_band[i] += u_mat[i][k] * g_low * r_hat[k]
            high_band[i] += u_mat[i][k] * g_high * r_hat[k]

    return {
        "eigenvalues": evals,
        "low_freq_trend": [round(x, 4) for x in low_band],
        "high_freq_local": [round(x, 4) for x in high_band],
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
