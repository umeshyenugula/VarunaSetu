package api

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestV2VerifyRunAndCheckEndpoints(t *testing.T) {
	store := NewStore(nil)
	h := NewHandler(store, false, time.Now)
	mux := http.NewServeMux()
	h.RegisterRoutes(mux)

	req := httptest.NewRequest(http.MethodPost, "/api/v2/verify/run", bytes.NewBufferString(`{"rain_mm":24.5,"sybil_boost_mm":35.0,"cycle_flow":110.0}`))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("POST /api/v2/verify/run status=%d body=%s", rec.Code, rec.Body.String())
	}

	var runBody map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &runBody); err != nil {
		t.Fatalf("decode run response: %v", err)
	}
	if runBody["peer_prediction"] == nil || runBody["reachability_tubes"] == nil {
		t.Fatalf("expected peer_prediction and reachability_tubes in /api/v2/verify/run response")
	}

	chkReq := httptest.NewRequest(http.MethodPost, "/api/v2/verify/check", bytes.NewBuffer(rec.Body.Bytes()))
	chkReq.Header.Set("Content-Type", "application/json")
	chkRec := httptest.NewRecorder()
	mux.ServeHTTP(chkRec, chkReq)
	if chkRec.Code != http.StatusOK {
		t.Fatalf("POST /api/v2/verify/check status=%d body=%s", chkRec.Code, chkRec.Body.String())
	}
	var chkBody struct {
		AllPassed bool `json:"all_passed"`
		Checks    []struct {
			Certificate string `json:"certificate"`
			Pass        bool   `json:"pass"`
		} `json:"checks"`
	}
	if err := json.Unmarshal(chkRec.Body.Bytes(), &chkBody); err != nil {
		t.Fatalf("decode check response: %v", err)
	}
	if !chkBody.AllPassed || len(chkBody.Checks) != 7 {
		t.Fatalf("expected all 7 certificate checks to pass, got all_passed=%v checks=%+v", chkBody.AllPassed, chkBody.Checks)
	}
}
