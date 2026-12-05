package api

import (
	"bytes"
	"crypto/ed25519"
	"encoding/base64"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"hydroledger-prototype/hydroledger/verifier"
	"hydroledger-prototype/hydroledger/verifier/identity"
	"hydroledger-prototype/hydroledger/verifier/spatial"
	"hydroledger-prototype/ledger"
)

func doReq(t *testing.T, mux *http.ServeMux, method, path string, body any, headers map[string]string) *httptest.ResponseRecorder {
	t.Helper()
	var buf bytes.Buffer
	if body != nil {
		if err := json.NewEncoder(&buf).Encode(body); err != nil {
			t.Fatal(err)
		}
	}
	req := httptest.NewRequest(method, path, &buf)
	req.Header.Set("Content-Type", "application/json")
	for k, v := range headers {
		req.Header.Set(k, v)
	}
	rr := httptest.NewRecorder()
	mux.ServeHTTP(rr, req)
	return rr
}

func TestEndToEndAcceptanceSuite(t *testing.T) {
	now := time.Date(2026, 12, 5, 10, 0, 0, 0, time.UTC)
	store := NewStore(nil)
	h := NewHandler(store, true, func() time.Time { return now })
	mux := http.NewServeMux()
	h.RegisterRoutes(mux)

	// Use RequireAuth=false for bootstrap org+admin creation, then enable RequireAuth=true
	adminKey := "admin-secret-key"
	h.RequireAuth = false
	rrOrg := doReq(t, mux, "POST", "/api/v1/organisations", map[string]any{"name": "Hyderabad Metro Water Org", "slug": "hmwo"}, nil)
	if rrOrg.Code != http.StatusCreated {
		t.Fatalf("TEST 1 org create failed: %d %s", rrOrg.Code, rrOrg.Body.String())
	}
	var org struct{ ID string `json:"id"` }
	_ = json.Unmarshal(rrOrg.Body.Bytes(), &org)

	rrOrgB := doReq(t, mux, "POST", "/api/v1/organisations", map[string]any{"name": "Other Org", "slug": "other-org"}, nil)
	var orgB struct{ ID string `json:"id"` }
	_ = json.Unmarshal(rrOrgB.Body.Bytes(), &orgB)

	_ = doReq(t, mux, "POST", "/api/v1/organisations/"+org.ID+"/memberships", map[string]any{
		"user_id": "u-admin", "role": "org_admin", "api_key": adminKey,
	}, nil)
	_ = doReq(t, mux, "POST", "/api/v1/organisations/"+org.ID+"/memberships", map[string]any{
		"user_id": "u-mgr", "role": "building_manager", "api_key": "mgr-key",
	}, nil)
	_ = doReq(t, mux, "POST", "/api/v1/organisations/"+orgB.ID+"/memberships", map[string]any{
		"user_id": "u-other", "role": "building_manager", "api_key": "other-key",
	}, nil)
	h.RequireAuth = true
	authHdr := map[string]string{"X-API-Key": "mgr-key"}

	// TEST 1 — BUILDING REGISTRATION
	cell, _ := spatial.CellAt(17.4435, 78.3772, 9)
	rrB := doReq(t, mux, "POST", "/api/v1/buildings", map[string]any{
		"external_id": "HYD-BLDG-01",
		"name":        "Green Meadows Apartments",
		"category":    "residential_apartment",
		"latitude":    17.4435,
		"longitude":   78.3772,
		"roof_area_m2": 400.0,
		"runoff_coeff": 0.85,
		"capacity_litres": 20000.0,
	}, authHdr)
	if rrB.Code != http.StatusCreated {
		t.Fatalf("TEST 1 building create failed: %d %s", rrB.Code, rrB.Body.String())
	}
	var bldg struct{ ID string `json:"id"` }
	_ = json.Unmarshal(rrB.Body.Bytes(), &bldg)

	rrSrcM := doReq(t, mux, "POST", "/api/v1/buildings/"+bldg.ID+"/sources", map[string]any{"source_type": "municipal", "name": "HMWSSB Inlet"}, authHdr)
	rrSrcB := doReq(t, mux, "POST", "/api/v1/buildings/"+bldg.ID+"/sources", map[string]any{"source_type": "borewell", "name": "Borewell 1"}, authHdr)
	rrSrcT := doReq(t, mux, "POST", "/api/v1/buildings/"+bldg.ID+"/sources", map[string]any{"source_type": "tanker", "name": "Tanker Bay"}, authHdr)
	var srcM, srcB, srcT struct{ ID string `json:"id"` }
	_ = json.Unmarshal(rrSrcM.Body.Bytes(), &srcM)
	_ = json.Unmarshal(rrSrcB.Body.Bytes(), &srcB)
	_ = json.Unmarshal(rrSrcT.Body.Bytes(), &srcT)

	rrTk := doReq(t, mux, "POST", "/api/v1/buildings/"+bldg.ID+"/tanks", map[string]any{
		"name": "UG Sump", "category": "underground", "geometry_type": "rectangular",
		"capacity_litres": 20000, "length_m": 4.0, "width_m": 2.5, "height_m": 2.0,
	}, authHdr)
	if rrTk.Code != http.StatusCreated {
		t.Fatalf("TEST 1 tank create failed: %d %s", rrTk.Code, rrTk.Body.String())
	}
	var tk struct{ ID string `json:"id"` }
	_ = json.Unmarshal(rrTk.Body.Bytes(), &tk)

	// TEST 2 — MUNICIPAL WATER
	rrM := doReq(t, mux, "POST", "/api/v1/water-sources/"+srcM.ID+"/measurements", map[string]any{
		"volume_litres": 3000.0, "reading_time": now.Add(-2 * time.Hour), "evidence_source": "municipal_meter",
	}, authHdr)
	if rrM.Code != http.StatusCreated {
		t.Fatalf("TEST 2 municipal reading failed: %d %s", rrM.Code, rrM.Body.String())
	}

	// TEST 3 — BOREWELL WATER (cumulative meter delta)
	prevCum, currCum := 10000.0, 11500.0
	rrBW := doReq(t, mux, "POST", "/api/v1/water-sources/"+srcB.ID+"/measurements", map[string]any{
		"reading_type": "cumulative", "prev_cumulative_value": prevCum, "cumulative_value": currCum,
		"reading_time": now.Add(-1 * time.Hour), "evidence_source": "borewell_meter",
	}, authHdr)
	if rrBW.Code != http.StatusCreated {
		t.Fatalf("TEST 3 borewell reading failed: %d %s", rrBW.Code, rrBW.Body.String())
	}

	// TEST 4 — TANKER DELIVERY (discrepancy detection)
	measTanker := 4000.0
	rrTD := doReq(t, mux, "POST", "/api/v1/buildings/"+bldg.ID+"/tanker-deliveries", map[string]any{
		"water_source_id": srcT.ID, "delivery_ref": "TNK-001", "claimed_litres": 6000.0, "measured_litres": measTanker,
	}, authHdr)
	if rrTD.Code != http.StatusCreated {
		t.Fatalf("TEST 4 tanker delivery failed: %d %s", rrTD.Code, rrTD.Body.String())
	}
	var tdResp struct {
		DiscrepancyStatus string  `json:"discrepancy_status"`
		DiscrepancyLitres float64 `json:"discrepancy_litres"`
	}
	_ = json.Unmarshal(rrTD.Body.Bytes(), &tdResp)
	if tdResp.DiscrepancyStatus != "DISCREPANCY_DETECTED" || tdResp.DiscrepancyLitres != 2000.0 {
		t.Fatalf("TEST 4 expected discrepancy 2000, got %+v", tdResp)
	}

	// TEST 5 & TEST 9 — RAINWATER HARVESTING + REPLAY PROTECTION (existing verifier & identity)
	kp, err := identity.GenerateKeyPair("rwh-dev-1")
	if err != nil {
		t.Fatal(err)
	}
	rrDev := doReq(t, mux, "POST", "/api/v1/devices", map[string]any{
		"id": "rwh-dev-1", "building_id": bldg.ID,
		"public_key_base64": base64.StdEncoding.EncodeToString(kp.PublicKey()),
	}, authHdr)
	if rrDev.Code != http.StatusCreated {
		t.Fatalf("device enroll failed: %d %s", rrDev.Code, rrDev.Body.String())
	}
	v, _ := verifier.New(verifier.DefaultConfig())
	rDec := v.Evaluate(verifier.Reading{
		DeviceID: "rwh-dev-1", Timestamp: now, ClaimedLitres: 1700, RoofAreaM2: 400, RunoffCoeff: 0.85,
		StoredLitres: 5000, CapacityLitres: 20000, RadarMM: 5.0, CellID: cell,
	})
	if rDec.State != verifier.StateAccept {
		t.Fatalf("TEST 5 expected ACCEPT, got %s", rDec.State)
	}

	reg := identity.NewRegistry()
	_ = reg.Enroll("rwh-dev-1", kp.PublicKey())
	idV, _ := identity.NewVerifier(identity.DefaultConfig(), reg, reg)
	signer, _ := identity.NewSigner("rwh-dev-1", kp.PrivateKey())
	env, _ := signer.Sign(now, "nonce-1", []byte(`{"v":1}`))
	if _, err := idV.Verify(env, now); err != nil {
		t.Fatalf("TEST 9 first verify failed: %v", err)
	}
	if _, err := idV.Verify(env, now); err == nil {
		t.Fatal("TEST 9 expected replay error on reused nonce")
	}

	// TEST 6 — STORAGE (opening & closing tank levels)
	_ = doReq(t, mux, "POST", "/api/v1/tanks/"+tk.ID+"/levels", map[string]any{
		"level_m": 1.0, "reading_time": now.Add(-3 * time.Hour),
	}, authHdr) // 10000 L opening
	rrL2 := doReq(t, mux, "POST", "/api/v1/tanks/"+tk.ID+"/levels", map[string]any{
		"level_m": 1.2, "reading_time": now.Add(-10 * time.Minute),
	}, authHdr) // 12000 L closing
	if rrL2.Code != http.StatusCreated {
		t.Fatalf("TEST 6 tank level failed: %d", rrL2.Code)
	}

	// Consumption
	_ = doReq(t, mux, "POST", "/api/v1/buildings/"+bldg.ID+"/consumption", map[string]any{
		"volume_litres": 2500.0, "reading_time": now.Add(-30 * time.Minute),
	}, authHdr)

	// TEST 7 — WATER ACCOUNTING
	rrRec := doReq(t, mux, "POST", "/api/v1/buildings/"+bldg.ID+"/reconciliation", map[string]any{
		"period_type": "daily",
	}, authHdr)
	if rrRec.Code != http.StatusOK {
		t.Fatalf("TEST 7 reconcile failed: %d %s", rrRec.Code, rrRec.Body.String())
	}

	// TEST 8 — SENSOR FAILURE (drift -> DEGRADED)
	drift := 0.35
	rrDH := doReq(t, mux, "POST", "/api/v1/devices/rwh-dev-1/health", map[string]any{
		"drift_score": drift,
	}, authHdr)
	if rrDH.Code != http.StatusOK {
		t.Fatalf("TEST 8 health update failed: %d", rrDH.Code)
	}
	if !bytes.Contains(rrDH.Body.Bytes(), []byte("DEGRADED")) {
		t.Fatalf("TEST 8 expected DEGRADED status, got %s", rrDH.Body.String())
	}

	// TEST 10 — CITY AGGREGATION
	rrCity := doReq(t, mux, "GET", "/api/v1/city/h3/9", nil, authHdr)
	if rrCity.Code != http.StatusOK || !bytes.Contains(rrCity.Body.Bytes(), []byte(cell)) {
		t.Fatalf("TEST 10 city H3 failed: %d %s", rrCity.Code, rrCity.Body.String())
	}

	// TEST 11 & 12 — DIGITAL TWIN & GROUND TRUTH EVALUATION
	rrSim := doReq(t, mux, "POST", "/api/v1/simulation/start", map[string]any{
		"scenario_id": "tanker_discrepancy", "seed": 99, "auto_step": true,
	}, authHdr)
	if rrSim.Code != http.StatusCreated {
		t.Fatalf("TEST 11 sim start failed: %d %s", rrSim.Code, rrSim.Body.String())
	}
	rrEval := doReq(t, mux, "POST", "/api/v1/simulation/evaluations", nil, authHdr)
	if rrEval.Code != http.StatusOK {
		t.Fatalf("TEST 12 eval failed: %d %s", rrEval.Code, rrEval.Body.String())
	}

	// TEST 13 — SECURITY (org isolation, ground truth protection, device revocation)
	rrCross := doReq(t, mux, "GET", "/api/v1/buildings/"+bldg.ID, nil, map[string]string{"X-API-Key": "other-key"})
	if rrCross.Code != http.StatusForbidden {
		t.Fatalf("TEST 13 expected 403 cross-org access, got %d", rrCross.Code)
	}
	rrGTDenied := doReq(t, mux, "GET", "/api/v1/simulation/ground-truth", nil, authHdr)
	if rrGTDenied.Code != http.StatusForbidden {
		t.Fatalf("TEST 13 expected 403 for ground truth as building_manager, got %d", rrGTDenied.Code)
	}
	rrRev := doReq(t, mux, "POST", "/api/v1/devices/rwh-dev-1/revoke", nil, authHdr)
	if rrRev.Code != http.StatusOK {
		t.Fatalf("TEST 13 device revoke failed: %d", rrRev.Code)
	}

	// TEST 14 — AUDIT (evidence records + SHA-256 ledger chain)
	rrEv := doReq(t, mux, "GET", "/api/v1/verification?building_id="+bldg.ID, nil, authHdr)
	if rrEv.Code != http.StatusOK || !bytes.Contains(rrEv.Body.Bytes(), []byte("source_measurement")) {
		t.Fatalf("TEST 14 expected evidence records, got %d %s", rrEv.Code, rrEv.Body.String())
	}
	l := ledger.New()
	_, pub, _ := ed25519.GenerateKey(nil)
	_ = pub
	if _, err := l.Append("evidence:"+bldg.ID, now); err != nil {
		t.Fatalf("TEST 14 ledger append failed: %v", err)
	}
	if err := l.Verify(); err != nil {
		t.Fatalf("TEST 14 ledger verify failed: %v", err)
	}
}
