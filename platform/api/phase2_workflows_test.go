package api

import (
	"encoding/json"
	"net/http"
	"testing"
	"time"
)

func TestPhase2EndToEndWorkflows(t *testing.T) {
	now := time.Date(2026, 12, 5, 14, 0, 0, 0, time.UTC)
	store := NewStore(nil)
	h := NewHandler(store, false, func() time.Time { return now })
	mux := http.NewServeMux()
	h.RegisterRoutes(mux)

	// ---- WORKFLOW A: Building Water Independence ----
	rrA := doReq(t, mux, "POST", "/api/v1/buildings", map[string]any{
		"external_id": "WF-BLDG-A", "name": "Building A", "category": "residential_apartment",
		"roof_area_m2": 500, "runoff_coeff": 0.85, "capacity_litres": 20000,
	}, nil)
	var bA struct{ ID string `json:"id"` }
	_ = json.Unmarshal(rrA.Body.Bytes(), &bA)

	rrB := doReq(t, mux, "POST", "/api/v1/buildings", map[string]any{
		"external_id": "WF-BLDG-B", "name": "Building B", "category": "commercial",
		"roof_area_m2": 300, "runoff_coeff": 0.85, "capacity_litres": 15000,
	}, nil)
	var bB struct{ ID string `json:"id"` }
	_ = json.Unmarshal(rrB.Body.Bytes(), &bB)

	rrSrc := doReq(t, mux, "POST", "/api/v1/buildings/"+bA.ID+"/sources", map[string]any{"source_type": "rainwater", "name": "RWH Roof"}, nil)
	var srcR struct{ ID string `json:"id"` }
	_ = json.Unmarshal(rrSrc.Body.Bytes(), &srcR)

	rrTk := doReq(t, mux, "POST", "/api/v1/buildings/"+bA.ID+"/tanks", map[string]any{
		"name": "RWH Sump", "category": "rainwater", "geometry_type": "rectangular",
		"capacity_litres": 20000, "length_m": 4, "width_m": 2.5, "height_m": 2,
	}, nil)
	var tkA struct{ ID string `json:"id"` }
	_ = json.Unmarshal(rrTk.Body.Bytes(), &tkA)

	_ = doReq(t, mux, "POST", "/api/v1/water-sources/"+srcR.ID+"/measurements", map[string]any{"volume_litres": 5000.0, "reading_time": now.Add(-1 * time.Hour)}, nil)
	_ = doReq(t, mux, "POST", "/api/v1/tanks/"+tkA.ID+"/levels", map[string]any{"level_m": 1.2, "reading_time": now.Add(-2 * time.Hour)}, nil)
	_ = doReq(t, mux, "POST", "/api/v1/tanks/"+tkA.ID+"/levels", map[string]any{"level_m": 1.5, "reading_time": now.Add(-5 * time.Minute)}, nil)
	_ = doReq(t, mux, "POST", "/api/v1/buildings/"+bA.ID+"/consumption", map[string]any{"volume_litres": 2000.0, "reading_time": now.Add(-30 * time.Minute)}, nil)
	_ = doReq(t, mux, "POST", "/api/v1/buildings/"+bA.ID+"/reconciliation", map[string]any{"period_type": "daily"}, nil)

	rrWIS := doReq(t, mux, "POST", "/api/v1/water-independence/recalculate", map[string]any{"building_id": bA.ID, "ward_id": "ward-1"}, nil)
	if rrWIS.Code != http.StatusOK {
		t.Fatalf("Workflow A WIS failed: %d %s", rrWIS.Code, rrWIS.Body.String())
	}
	var wisResp struct {
		OverallScore float64 `json:"overall_score"`
		Status       string  `json:"status"`
	}
	_ = json.Unmarshal(rrWIS.Body.Bytes(), &wisResp)
	if wisResp.Status != "COMPLETE" || wisResp.OverallScore <= 0 {
		t.Fatalf("Workflow A expected COMPLETE WIS > 0, got %+v", wisResp)
	}

	// ---- WORKFLOW B: Rainwater Bank Surplus Allocation & Credits ----
	_ = doReq(t, mux, "POST", "/api/v1/bank/participants", map[string]any{
		"building_id": bA.ID, "ward_id": "ward-1", "allow_surplus_sharing": true, "essential_reserve_litres": 3000, "safety_margin_litres": 1000,
	}, nil)
	_ = doReq(t, mux, "POST", "/api/v1/bank/participants", map[string]any{
		"building_id": bB.ID, "ward_id": "ward-1", "allow_tanker_receiving": true,
	}, nil)

	rrSur := doReq(t, mux, "POST", "/api/v1/bank/surplus", map[string]any{
		"building_id": bA.ID, "ward_id": "ward-1", "closing_storage_litres": 15000, "expected_demand_24h_litres": 4000, "verified_fraction": 1.0,
	}, nil)
	if rrSur.Code != http.StatusCreated {
		t.Fatalf("Workflow B surplus failed: %d %s", rrSur.Code, rrSur.Body.String())
	}
	rrDem := doReq(t, mux, "POST", "/api/v1/bank/demand", map[string]any{
		"building_id": bB.ID, "ward_id": "ward-1", "requested_litres": 4000,
	}, nil)
	if rrDem.Code != http.StatusCreated {
		t.Fatalf("Workflow B demand failed: %d %s", rrDem.Code, rrDem.Body.String())
	}
	rrMatch := doReq(t, mux, "POST", "/api/v1/bank/match", map[string]any{"ward_id": "ward-1"}, nil)
	if rrMatch.Code != http.StatusCreated {
		t.Fatalf("Workflow B match failed: %d %s", rrMatch.Code, rrMatch.Body.String())
	}
	var plan struct {
		ID                 string  `json:"id"`
		TotalAllocatedL    float64 `json:"total_allocated_litres"`
	}
	_ = json.Unmarshal(rrMatch.Body.Bytes(), &plan)
	if plan.TotalAllocatedL != 4000 {
		t.Fatalf("Workflow B expected 4000L matched, got %.2f", plan.TotalAllocatedL)
	}
	rrApp := doReq(t, mux, "POST", "/api/v1/allocation/plans/"+plan.ID+"/approve", map[string]any{"reason": "operator ok"}, nil)
	if rrApp.Code != http.StatusOK {
		t.Fatalf("Workflow B approve failed: %d", rrApp.Code)
	}
	rrConf := doReq(t, mux, "POST", "/api/v1/bank/transfers/"+plan.ID+"/confirm", map[string]any{
		"from_building_id": bA.ID, "to_building_id": bB.ID, "delivered_litres": 4000,
	}, nil)
	if rrConf.Code != http.StatusCreated {
		t.Fatalf("Workflow B confirm transfer failed: %d %s", rrConf.Code, rrConf.Body.String())
	}
	rrVer := doReq(t, mux, "GET", "/api/v1/credits/ledger/verify", nil, nil)
	if rrVer.Code != http.StatusOK {
		t.Fatalf("Workflow B credit verify failed: %d", rrVer.Code)
	}

	// ---- WORKFLOW C & D: Tanker Dispatch & Hydraulic Overflow ----
	_ = doReq(t, mux, "POST", "/api/v1/allocation/nodes", map[string]any{
		"id": "n-sup", "ward_id": "ward-2", "node_type": "rwh_structure", "name": "High Tank",
		"elevation_m": 540, "capacity_litres": 20000, "available_litres": 8000, "water_quality_status": "NON_POTABLE_RWH", "transfer_permitted": true,
	}, nil)
	_ = doReq(t, mux, "POST", "/api/v1/allocation/nodes", map[string]any{
		"id": "n-pit", "ward_id": "ward-2", "node_type": "recharge_pit", "name": "Recharge Pit",
		"elevation_m": 525, "capacity_litres": 10000, "available_litres": 1000, "required_quality": "NON_POTABLE_RWH", "transfer_permitted": true,
	}, nil)
	_ = doReq(t, mux, "POST", "/api/v1/allocation/edges", map[string]any{
		"from_node_id": "n-sup", "to_node_id": "n-pit", "transfer_mode": "hydraulic_overflow",
		"distance_km": 0.1, "pipe_capacity_lph": 5000, "elevation_drop_m": 15, "hydraulically_feasible": true,
	}, nil)
	rrHyd := doReq(t, mux, "POST", "/api/v1/allocation/plan", map[string]any{"ward_id": "ward-2", "transfer_mode": "hydraulic_overflow"}, nil)
	if rrHyd.Code != http.StatusCreated {
		t.Fatalf("Workflow D hydraulic plan failed: %d %s", rrHyd.Code, rrHyd.Body.String())
	}

	// ---- WORKFLOW E: Integrated City Scenario ----
	rrSim := doReq(t, mux, "POST", "/api/v1/simulation/start", map[string]any{
		"scenario_id": "water_credit_issuance_transfer", "seed": 42, "auto_step": true,
	}, nil)
	if rrSim.Code != http.StatusCreated {
		t.Fatalf("Workflow E sim start failed: %d %s", rrSim.Code, rrSim.Body.String())
	}
	var simResp struct {
		MeanWIS       float64 `json:"mean_wis"`
		CreditsIssued float64 `json:"credits_issued_kl"`
	}
	_ = json.Unmarshal(rrSim.Body.Bytes(), &simResp)
	if simResp.MeanWIS <= 0 || simResp.CreditsIssued <= 0 {
		t.Fatalf("Workflow E expected positive MeanWIS and CreditsIssued, got %+v", simResp)
	}
}
