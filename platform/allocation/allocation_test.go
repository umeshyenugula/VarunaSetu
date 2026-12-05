package allocation

import (
	"testing"
	"time"
)

func TestTankerAndHydraulicSeparation(t *testing.T) {
	now := time.Now().UTC()
	nodes := []Node{
		{ID: "sup-1", WardID: "w1", NodeType: "tanker_depot", ElevationM: 520, CapacityLitres: 50000, AvailableLitres: 20000, WaterQualityStatus: "POTABLE", TransferPermitted: true},
		{ID: "dem-1", WardID: "w1", NodeType: "residential", ElevationM: 535, CapacityLitres: 20000, AvailableLitres: 2000, DemandLitres: 8000, RequiredQuality: "POTABLE", Priority: 2},
		{ID: "pit-1", WardID: "w1", NodeType: "recharge_pit", ElevationM: 510, CapacityLitres: 15000, AvailableLitres: 1000, RequiredQuality: "NON_POTABLE_RWH"},
	}
	edges := []Edge{
		{ID: "e1", FromNodeID: "sup-1", ToNodeID: "dem-1", TransferMode: ModeTanker, DistanceKM: 2.4, TravelTimeMin: 12, CostPerKL: 120, TankerCapacityL: 6000, Active: true},
		{ID: "e2", FromNodeID: "sup-1", ToNodeID: "dem-1", TransferMode: ModeHydraulicOverflow, DistanceKM: 0.2, PipeCapacityLPH: 5000, HydraulicallyFeasible: true, Active: true}, // uphill! must reject
		{ID: "e3", FromNodeID: "sup-1", ToNodeID: "pit-1", TransferMode: ModeHydraulicOverflow, DistanceKM: 0.1, PipeCapacityLPH: 4000, ElevationDropM: 10, HydraulicallyFeasible: true, Active: true},
	}

	tPlan := PlanTankerAllocation("plan-t", "w1", nodes, edges, 10000, true, now)
	if len(tPlan.Items) != 1 || tPlan.Items[0].RecommendedLitres != 6000 {
		t.Fatalf("expected 6000 L tanker cap allocation, got %+v", tPlan)
	}
	if err := tPlan.Decide(true, "op-1", "approved", now); err != nil || tPlan.Status != PlanApproved {
		t.Fatalf("expected approval to succeed, got %v / %s", err, tPlan.Status)
	}

	hPlan := PlanHydraulicOverflow("plan-h", "w1", nodes, edges, true, now)
	if len(hPlan.Items) != 1 || hPlan.Items[0].DemandNodeID != "pit-1" {
		t.Fatalf("expected only downhill pit-1 feasible, got %+v", hPlan)
	}
	if len(hPlan.RejectedAlternatives) != 1 {
		t.Fatalf("expected uphill hydraulic edge rejected, got %+v", hPlan.RejectedAlternatives)
	}
}
