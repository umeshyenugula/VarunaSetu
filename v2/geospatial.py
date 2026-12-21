"""Stage 1: Zero-Sensor Geospatial Graph Construction & Uncertainty Boxes."""
from dataclasses import dataclass, asdict
import hashlib
import json
from typing import Any, Dict, List, Tuple


@dataclass
class ParameterBox:
    area_min: float
    area_max: float
    coeff_min: float
    coeff_max: float
    infil_min: float
    infil_max: float


@dataclass
class HydroNode:
    cell_id: str
    elevation_m: float
    capacity_l: float
    box: ParameterBox


@dataclass
class FlowEdge:
    src: str
    dst: str
    slope: float
    capacity_l: float


def build_catchment_prior(
    nodes: List[HydroNode],
    edges: List[FlowEdge],
    stac_tiles: List[str],
) -> Dict[str, Any]:
    node_payload = [
        {
            "cell_id": n.cell_id,
            "elevation_m": round(n.elevation_m, 3),
            "capacity_l": round(n.capacity_l, 2),
            "theta": asdict(n.box),
        }
        for n in nodes
    ]
    edge_payload = [asdict(e) for e in edges]
    manifest = {
        "stac_tiles": sorted(stac_tiles),
        "nodes": node_payload,
        "edges": edge_payload,
    }
    canonical = json.dumps(manifest, sort_keys=True).encode("utf-8")
    root_stac = hashlib.sha256(canonical).hexdigest()
    return {
        "artifact": "catchment_prior.json",
        "root_stac": root_stac,
        "node_count": len(nodes),
        "edge_count": len(edges),
        "manifest": manifest,
    }
