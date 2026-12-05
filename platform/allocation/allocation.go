// Package allocation implements the Spatial-Graph Water Allocation Engine
// with separate models for Tanker Routing and Hydraulic Overflow Diversion,
// plus manual operator approval workflows.
package allocation

import (
	"errors"
	"fmt"
	"math"
	"sort"
	"time"
)

type TransferMode string

const (
	ModeTanker            TransferMode = "tanker"
	ModeHydraulicOverflow TransferMode = "hydraulic_overflow"
)

type PlanStatus string

const (
	PlanPendingApproval PlanStatus = "PENDING_APPROVAL"
	PlanApproved        PlanStatus = "APPROVED"
	PlanRejected        PlanStatus = "REJECTED"
)

type Node struct {
	ID                 string  `json:"id"`
	BuildingID         string  `json:"building_id,omitempty"`
	WardID             string  `json:"ward_id"`
	H3Index            string  `json:"h3_index,omitempty"`
	NodeType           string  `json:"node_type"`
	Name               string  `json:"name"`
	ElevationM         float64 `json:"elevation_m"`
	CapacityLitres     float64 `json:"capacity_litres"`
	AvailableLitres    float64 `json:"available_litres"`
	DemandLitres       float64 `json:"demand_litres"`
	RequiredQuality    string  `json:"required_quality"`     // POTABLE | NON_POTABLE_RWH | TREATED_GREYWATER
	WaterQualityStatus string  `json:"water_quality_status"` // POTABLE | NON_POTABLE_RWH | TREATED_GREYWATER | RESTRICTED
	TransferPermitted  bool    `json:"transfer_permitted"`
	Priority           int     `json:"priority"` // higher = more urgent
}

type Edge struct {
	ID                    string       `json:"id"`
	FromNodeID            string       `json:"from_node_id"`
	ToNodeID              string       `json:"to_node_id"`
	TransferMode          TransferMode `json:"transfer_mode"`
	DistanceKM            float64      `json:"distance_km"`
	TravelTimeMin         float64      `json:"travel_time_min"`
	CostPerKL             float64      `json:"cost_per_kl"`
	TankerCapacityL       float64      `json:"tanker_capacity_l,omitempty"`
	PipeCapacityLPH       float64      `json:"pipe_capacity_lph,omitempty"`
	ElevationDropM        float64      `json:"elevation_drop_m,omitempty"`
	HydraulicallyFeasible bool         `json:"hydraulically_feasible"`
	Active                bool         `json:"active"`
}

type PlanItem struct {
	SupplyNodeID       string       `json:"supply_node_id"`
	DemandNodeID       string       `json:"demand_node_id"`
	TransferMode       TransferMode `json:"transfer_mode"`
	RecommendedLitres  float64      `json:"recommended_litres"`
	DistanceKM         float64      `json:"distance_km"`
	TravelTimeMin      float64      `json:"travel_time_min"`
	EstimatedCost      float64      `json:"estimated_cost"`
	Feasible           bool         `json:"feasible"`
	WaterQualityStatus string       `json:"water_quality_status"`
	EvidenceConfidence float64      `json:"evidence_confidence"`
	Explanation        string       `json:"explanation"`
}

type RejectedAlternative struct {
	SupplyNodeID string       `json:"supply_node_id"`
	DemandNodeID string       `json:"demand_node_id"`
	TransferMode TransferMode `json:"transfer_mode"`
	Reason       string       `json:"reason"`
}

type Plan struct {
	ID                   string                `json:"id"`
	WardID               string                `json:"ward_id"`
	TransferMode         TransferMode          `json:"transfer_mode"`
	Status               PlanStatus            `json:"status"`
	TotalAllocatedLitres float64               `json:"total_allocated_litres"`
	TotalUnmetDemandL    float64               `json:"total_unmet_demand_litres"`
	EstimatedTotalCost   float64               `json:"estimated_total_cost"`
	Items                []PlanItem            `json:"items"`
	RejectedAlternatives []RejectedAlternative `json:"rejected_alternatives,omitempty"`
	ApprovalActor        string                `json:"approval_actor,omitempty"`
	ApprovalReason       string                `json:"approval_reason,omitempty"`
	ApprovedAt           *time.Time            `json:"approved_at,omitempty"`
	IsSimulated          bool                  `json:"is_simulated"`
	CreatedAt            time.Time             `json:"created_at"`
}

func qualityCompatible(supplyQ, requiredQ string) bool {
	if supplyQ == "RESTRICTED" {
		return false
	}
	if requiredQ == "" || requiredQ == "NON_POTABLE_RWH" {
		return true
	}
	if requiredQ == "POTABLE" {
		return supplyQ == "POTABLE"
	}
	return supplyQ == requiredQ || supplyQ == "POTABLE"
}

// PlanTankerAllocation computes a capacity-constrained, cost-ordered tanker
// allocation plan. Requires manual approval before execution.
func PlanTankerAllocation(id, wardID string, nodes []Node, edges []Edge, maxTankerCapL float64, isSim bool, now time.Time) Plan {
	if maxTankerCapL <= 0 {
		maxTankerCapL = 10000
	}
	nodeMap := make(map[string]Node, len(nodes))
	supplyLeft := make(map[string]float64)
	demandLeft := make(map[string]float64)
	var demandIDs []string

	for _, n := range nodes {
		nodeMap[n.ID] = n
		if n.AvailableLitres > 0 && n.TransferPermitted {
			supplyLeft[n.ID] = n.AvailableLitres
		}
		if n.DemandLitres > 0 {
			demandLeft[n.ID] = n.DemandLitres
			demandIDs = append(demandIDs, n.ID)
		}
	}
	sort.Slice(demandIDs, func(i, j int) bool {
		return nodeMap[demandIDs[i]].Priority > nodeMap[demandIDs[j]].Priority
	})

	var items []PlanItem
	var rejected []RejectedAlternative
	var totalAlloc, totalCost float64

	for _, dID := range demandIDs {
		dNode := nodeMap[dID]
		var candidates []Edge
		for _, e := range edges {
			if !e.Active || e.TransferMode != ModeTanker || e.ToNodeID != dID {
				continue
			}
			sNode, ok := nodeMap[e.FromNodeID]
			if !ok {
				continue
			}
			if !sNode.TransferPermitted {
				rejected = append(rejected, RejectedAlternative{sNode.ID, dID, ModeTanker, "supply node transfer permission disabled"})
				continue
			}
			if !qualityCompatible(sNode.WaterQualityStatus, dNode.RequiredQuality) {
				rejected = append(rejected, RejectedAlternative{sNode.ID, dID, ModeTanker, fmt.Sprintf("water quality mismatch (%s vs required %s)", sNode.WaterQualityStatus, dNode.RequiredQuality)})
				continue
			}
			candidates = append(candidates, e)
		}

		sort.Slice(candidates, func(i, j int) bool {
			if candidates[i].CostPerKL != candidates[j].CostPerKL {
				return candidates[i].CostPerKL < candidates[j].CostPerKL
			}
			return candidates[i].DistanceKM < candidates[j].DistanceKM
		})

		for _, e := range candidates {
			if demandLeft[dID] <= 0 {
				break
			}
			avail := supplyLeft[e.FromNodeID]
			if avail <= 0 {
				continue
			}
			capLimit := maxTankerCapL
			if e.TankerCapacityL > 0 && e.TankerCapacityL < capLimit {
				capLimit = e.TankerCapacityL
			}
			destHeadroom := dNode.CapacityLitres - dNode.AvailableLitres
			if dNode.CapacityLitres <= 0 {
				destHeadroom = demandLeft[dID]
			}
			qty := math.Min(demandLeft[dID], math.Min(avail, math.Min(capLimit, math.Max(0, destHeadroom))))
			if qty <= 0 {
				rejected = append(rejected, RejectedAlternative{e.FromNodeID, dID, ModeTanker, "destination storage headroom exhausted"})
				continue
			}
			cost := math.Round((qty/1000.0)*e.CostPerKL*100) / 100
			supplyLeft[e.FromNodeID] -= qty
			demandLeft[dID] -= qty
			totalAlloc += qty
			totalCost += cost
			items = append(items, PlanItem{
				SupplyNodeID:       e.FromNodeID,
				DemandNodeID:       dID,
				TransferMode:       ModeTanker,
				RecommendedLitres:  math.Round(qty*100) / 100,
				DistanceKM:         e.DistanceKM,
				TravelTimeMin:      e.TravelTimeMin,
				EstimatedCost:      cost,
				Feasible:           true,
				WaterQualityStatus: nodeMap[e.FromNodeID].WaterQualityStatus,
				EvidenceConfidence: 0.9,
				Explanation:        fmt.Sprintf("Lowest-cost feasible tanker match (%.2f km, %.1f min); requires manual dispatch approval.", e.DistanceKM, e.TravelTimeMin),
			})
		}
	}

	var unmet float64
	for _, rem := range demandLeft {
		unmet += rem
	}

	return Plan{
		ID:                   id,
		WardID:               wardID,
		TransferMode:         ModeTanker,
		Status:               PlanPendingApproval,
		TotalAllocatedLitres: math.Round(totalAlloc*100) / 100,
		TotalUnmetDemandL:    math.Round(unmet*100) / 100,
		EstimatedTotalCost:   math.Round(totalCost*100) / 100,
		Items:                items,
		RejectedAlternatives: rejected,
		IsSimulated:          isSim,
		CreatedAt:            now.UTC(),
	}
}

// PlanHydraulicOverflow evaluates physical overflow diversion feasibility.
// Geographic proximity alone is never treated as proof of hydraulic flow.
func PlanHydraulicOverflow(id, wardID string, nodes []Node, edges []Edge, isSim bool, now time.Time) Plan {
	nodeMap := make(map[string]Node, len(nodes))
	for _, n := range nodes {
		nodeMap[n.ID] = n
	}

	var items []PlanItem
	var rejected []RejectedAlternative
	var totalAlloc float64

	for _, e := range edges {
		if !e.Active || e.TransferMode != ModeHydraulicOverflow {
			continue
		}
		from, ok1 := nodeMap[e.FromNodeID]
		to, ok2 := nodeMap[e.ToNodeID]
		if !ok1 || !ok2 {
			continue
		}
		if !e.HydraulicallyFeasible || (from.ElevationM <= to.ElevationM && e.ElevationDropM <= 0) {
			rejected = append(rejected, RejectedAlternative{from.ID, to.ID, ModeHydraulicOverflow, "insufficient hydraulic gradient or unverified pipe connection"})
			continue
		}
		if e.PipeCapacityLPH <= 0 {
			rejected = append(rejected, RejectedAlternative{from.ID, to.ID, ModeHydraulicOverflow, "zero pipe/channel flow capacity"})
			continue
		}
		if !qualityCompatible(from.WaterQualityStatus, to.RequiredQuality) {
			rejected = append(rejected, RejectedAlternative{from.ID, to.ID, ModeHydraulicOverflow, "water quality incompatible with destination"})
			continue
		}
		headroom := math.Max(0, to.CapacityLitres-to.AvailableLitres)
		qty := math.Min(from.AvailableLitres, math.Min(e.PipeCapacityLPH, headroom))
		if qty <= 0 {
			rejected = append(rejected, RejectedAlternative{from.ID, to.ID, ModeHydraulicOverflow, "no overflow volume or destination capacity available"})
			continue
		}
		note := "Gravity-fed hydraulic overflow diversion feasible within pipe and destination capacity."
		if to.NodeType == "recharge_pit" {
			note += " Note: recharge-pit inlet volume does not prove verified aquifer recharge."
		}
		totalAlloc += qty
		items = append(items, PlanItem{
			SupplyNodeID:       from.ID,
			DemandNodeID:       to.ID,
			TransferMode:       ModeHydraulicOverflow,
			RecommendedLitres:  math.Round(qty*100) / 100,
			DistanceKM:         e.DistanceKM,
			Feasible:           true,
			WaterQualityStatus: from.WaterQualityStatus,
			EvidenceConfidence: 0.85,
			Explanation:        note,
		})
	}

	return Plan{
		ID:                   id,
		WardID:               wardID,
		TransferMode:         ModeHydraulicOverflow,
		Status:               PlanPendingApproval,
		TotalAllocatedLitres: math.Round(totalAlloc*100) / 100,
		Items:                items,
		RejectedAlternatives: rejected,
		IsSimulated:          isSim,
		CreatedAt:            now.UTC(),
	}
}

func (p *Plan) Decide(approve bool, actor, reason string, now time.Time) error {
	if p.Status != PlanPendingApproval {
		return errors.New("plan is already decided")
	}
	if actor == "" {
		return errors.New("actor is required")
	}
	t := now.UTC()
	p.ApprovalActor = actor
	p.ApprovalReason = reason
	p.ApprovedAt = &t
	if approve {
		p.Status = PlanApproved
	} else {
		p.Status = PlanRejected
	}
	return nil
}
