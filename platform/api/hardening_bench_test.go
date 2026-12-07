package api

import (
	"crypto/ed25519"
	"encoding/base64"
	"encoding/json"
	"net/http"
	"testing"
	"time"

	"hydroledger-prototype/hydroledger/verifier"
	"hydroledger-prototype/hydroledger/verifier/spatial"
)

func TestHardeningEndpointsAndSecurity(t *testing.T) {
	now := time.Date(2026, 12, 7, 12, 0, 0, 0, time.UTC)
	store := NewStore(nil)
	h := NewHandler(store, false, func() time.Time { return now })
	mux := http.NewServeMux()
	h.RegisterRoutes(mux)

	cell, _ := spatial.CellAt(17.4435, 78.3772, 9)

	// 1. Register building & device, rotate key
	rrB := doReq(t, mux, "POST", "/api/v1/buildings", map[string]any{
		"external_id": "HRD-B1", "name": "Hardening Block", "category": "commercial", "capacity_litres": 20000,
	}, nil)
	var b struct{ ID string `json:"id"` }
	_ = json.Unmarshal(rrB.Body.Bytes(), &b)

	pub1, _, _ := ed25519.GenerateKey(nil)
	pub2, _, _ := ed25519.GenerateKey(nil)
	_ = doReq(t, mux, "POST", "/api/v1/devices", map[string]any{
		"id": "dev-rot-1", "building_id": b.ID, "public_key_base64": base64.StdEncoding.EncodeToString(pub1),
	}, nil)
	rrRot := doReq(t, mux, "POST", "/api/v1/devices/dev-rot-1/rotate-key", map[string]any{
		"new_public_key_base64": base64.StdEncoding.EncodeToString(pub2),
	}, nil)
	if rrRot.Code != http.StatusOK {
		t.Fatalf("key rotation failed: %d %s", rrRot.Code, rrRot.Body.String())
	}

	// 2. Independent Rainfall Station & Observation
	rrSt := doReq(t, mux, "POST", "/api/v1/rainfall/stations", map[string]any{
		"id": "st-hyd-1", "name": "HITEC Gauge", "h3_index": cell, "latitude": 17.4435, "longitude": 78.3772,
	}, nil)
	if rrSt.Code != http.StatusCreated {
		t.Fatalf("station register failed: %d", rrSt.Code)
	}
	_ = doReq(t, mux, "POST", "/api/v1/rainfall/observations", map[string]any{
		"provider_id": "manual_station", "station_id": "st-hyd-1", "h3_index": cell, "rainfall_mm": 14.2, "observed_at": now.Add(-5 * time.Minute),
	}, nil)
	rrEv := doReq(t, mux, "GET", "/api/v1/rainfall/evidence/"+cell, nil, nil)
	if rrEv.Code != http.StatusOK {
		t.Fatalf("resolve rain evidence failed: %d", rrEv.Code)
	}

	// 3. Water Quality
	rrWQ := doReq(t, mux, "POST", "/api/v1/quality", map[string]any{
		"building_id": b.ID, "ph": 7.1, "turbidity_ntu": 0.8, "conductivity_us": 420, "temperature_c": 24, "evidence_level": "SENSOR_SCREENED",
	}, nil)
	if rrWQ.Code != http.StatusCreated {
		t.Fatalf("water quality failed: %d", rrWQ.Code)
	}

	// 4. Audit Ledger Checkpoint + Verify
	_, _ = store.auditLedger.Append("hardening:test", now)
	rrCP := doReq(t, mux, "POST", "/api/v1/ledger/checkpoint", nil, nil)
	if rrCP.Code != http.StatusCreated {
		t.Fatalf("checkpoint publish failed: %d %s", rrCP.Code, rrCP.Body.String())
	}
	rrLV := doReq(t, mux, "POST", "/api/v1/ledger/verify", nil, nil)
	if rrLV.Code != http.StatusOK {
		t.Fatalf("ledger verify failed: %d", rrLV.Code)
	}

	// 5. Lineage, KPIs, Readyz, Metrics, Rate Limiter
	if rr := doReq(t, mux, "GET", "/api/v1/buildings/"+b.ID+"/lineage", nil, nil); rr.Code != http.StatusOK {
		t.Fatalf("lineage failed: %d", rr.Code)
	}
	if rr := doReq(t, mux, "GET", "/api/v1/kpis", nil, nil); rr.Code != http.StatusOK {
		t.Fatalf("kpis failed: %d", rr.Code)
	}
	if rr := doReq(t, mux, "GET", "/readyz", nil, nil); rr.Code != http.StatusOK {
		t.Fatalf("readyz failed: %d", rr.Code)
	}
	if rr := doReq(t, mux, "GET", "/metrics", nil, nil); rr.Code != http.StatusOK {
		t.Fatalf("metrics failed: %d", rr.Code)
	}

	rl := NewRateLimiter(1, 2)
	if !rl.Allow("127.0.0.1", now) || !rl.Allow("127.0.0.1", now) || rl.Allow("127.0.0.1", now) {
		t.Fatal("rate limiter burst/exhaustion check failed")
	}
}

func TestScaleSyntheticThroughput100k(t *testing.T) {
	v, err := verifier.New(verifier.DefaultConfig())
	if err != nil {
		t.Fatal(err)
	}
	now := time.Now().UTC()
	cell, _ := spatial.CellAt(17.4435, 78.3772, 9)
	start := time.Now()
	const total = 100000
	var accepted int
	for i := 0; i < total; i++ {
		d := v.Evaluate(verifier.Reading{
			DeviceID:       "bench-dev-" + string(rune('A'+(i%100))),
			Timestamp:      now.Add(time.Duration(i) * time.Millisecond),
			ClaimedLitres:  1200,
			RoofAreaM2:     300,
			RunoffCoeff:    0.85,
			StoredLitres:   5000,
			CapacityLitres: 20000,
			RadarMM:        5.0,
			CellID:         cell,
		})
		if d.State == verifier.StateAccept {
			accepted++
		}
	}
	elapsed := time.Since(start)
	if accepted == 0 {
		t.Fatal("expected accepted readings in 100k scale test")
	}
	t.Logf("Evaluated %d synthetic telemetry events across 100 virtual devices in %v (%.0f events/sec)", total, elapsed, float64(total)/elapsed.Seconds())
}
