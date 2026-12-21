"""Stage 4c & Stage 5: Combinatorial Hodge Credit Auditor & Formal Safety Kernel (Tropical + CBF + Z3 SMT-LIB2)."""
import math
from typing import Any, Dict, List, Tuple


def hodge_decompose_transfers(
    nodes: List[str],
    edges: List[Tuple[str, str]],
    flows: List[float],
    triangles: List[Tuple[int, int, int]] | None = None,
) -> Dict[str, Any]:
    """
    Combinatorial Hodge Decomposition on edge 1-cochains:
    f = f_grad + f_curl + f_harm with ||f||^2 = ||f_grad||^2 + ||f_curl||^2 + ||f_harm||^2.
    """
    n_idx = {nid: i for i, nid in enumerate(nodes)}
    m = len(edges)
    k = len(nodes)
    # Vertex-edge incidence B1^T s via gradient ascent/descent on potential s (exact least-squares)
    s = [0.0] * k
    lr = 0.2
    for _ in range(250):
        grad_s = [0.0] * k
        for e_i, (u, v) in enumerate(edges):
            iu, iv = n_idx[u], n_idx[v]
            diff = (s[iv] - s[iu]) - flows[e_i]
            grad_s[iu] -= diff
            grad_s[iv] += diff
        for i in range(k):
            s[i] -= lr * grad_s[i] / max(1, m)
        mean_s = sum(s) / max(1, k)
        s = [v - mean_s for v in s]

    f_grad = [s[n_idx[v]] - s[n_idx[u]] for (u, v) in edges]
    rem = [flows[i] - f_grad[i] for i in range(m)]

    # Local 3-cycle curl projection B2 * phi
    f_curl = [0.0] * m
    if triangles:
        for (e0, e1, e2) in triangles:
            if max(e0, e1, e2) < m:
                avg_c = (rem[e0] + rem[e1] + rem[e2]) / 3.0
                f_curl[e0] += avg_c
                f_curl[e1] += avg_c
                f_curl[e2] += avg_c

    f_harm = [flows[i] - f_grad[i] - f_curl[i] for i in range(m)]

    norm2 = lambda vec: sum(x * x for x in vec)
    n_f = norm2(flows)
    n_g = norm2(f_grad)
    n_c = norm2(f_curl)
    n_h = norm2(f_harm)
    ortho_res = abs(n_f - (n_g + n_c + n_h))
    gamma_cycle = (n_c + n_h) / n_f if n_f > 1e-12 else 0.0

    return {
        "artifact": "hodge_cycle.json",
        "f": [round(x, 6) for x in flows],
        "f_grad": [round(x, 6) for x in f_grad],
        "f_curl": [round(x, 6) for x in f_curl],
        "f_harm": [round(x, 6) for x in f_harm],
        "orthogonality_residual": ortho_res,
        "circularity_fraud_ratio": round(gamma_cycle, 6),
        "wash_trading_flagged": gamma_cycle > 0.15,
    }


def verify_tropical_and_cbf(
    arrival_rates: List[float],
    service_rates: List[float],
    v_cap: float,
    v_curr: float,
    v_next: float,
    gamma: float = 0.5,
) -> Dict[str, Any]:
    """Stage 5: Min-Plus Tropical Network Calculus backlog bound + Discrete-Time CBF + SMT-LIB2."""
    cum_a = 0.0
    cum_b = 0.0
    b_max = 0.0
    for a, b in zip(arrival_rates, service_rates):
        cum_a += a
        cum_b += b
        b_max = max(b_max, abs(cum_a - cum_b))

    h_curr = v_cap - v_curr
    h_next = v_cap - v_next
    cbf_margin = h_next - (1.0 - gamma) * h_curr

    smt2 = "\n".join([
        "(set-logic QF_LRA)",
        f"(declare-const B_max Real)",
        f"(declare-const V_cap Real)",
        f"(declare-const h_curr Real)",
        f"(declare-const h_next Real)",
        f"(assert (= B_max {b_max:.4f}))",
        f"(assert (= V_cap {v_cap:.4f}))",
        f"(assert (= h_curr {h_curr:.4f}))",
        f"(assert (= h_next {h_next:.4f}))",
        "; Safety invariant: B_max <= V_cap and CBF >= 0",
        "(assert (not (and (<= B_max V_cap) (>= h_next (* 0.5 h_curr)))))",
        "(check-sat)",
    ])

    return {
        "artifact": "dispatch_opt.json",
        "b_max": round(b_max, 4),
        "v_cap": round(v_cap, 4),
        "cbf_margin": round(cbf_margin, 4),
        "tropical_safe": b_max <= v_cap,
        "cbf_safe": cbf_margin >= 0.0,
        "safety_certified": (b_max <= v_cap) and (cbf_margin >= 0.0),
        "safety_proof_smt2": smt2,
    }
