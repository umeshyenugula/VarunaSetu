package api

import (
	"encoding/json"
	"net/http"
	"testing"
	"time"
)

func TestMetricsAndMLEndpoints(t *testing.T) {
	now := time.Date(2026, 12, 8, 10, 0, 0, 0, time.UTC)
	store := NewStore(nil)
	h := NewHandler(store, false, func() time.Time { return now })
	mux := http.NewServeMux()
	h.RegisterRoutes(mux)

	if rr := doReq(t, mux, "POST", "/api/v1/demo/seed", map[string]any{"count": 10}, nil); rr.Code != http.StatusCreated {
		t.Fatalf("seed failed: %d %s", rr.Code, rr.Body.String())
	}

	rrCat := doReq(t, mux, "GET", "/api/v1/metrics/catalog", nil, nil)
	if rrCat.Code != http.StatusOK {
		t.Fatalf("catalog failed: %d", rrCat.Code)
	}

	rrExec := doReq(t, mux, "GET", "/api/v1/metrics/executive", nil, nil)
	if rrExec.Code != http.StatusOK {
		t.Fatalf("executive metrics failed: %d", rrExec.Code)
	}
	var execResp struct {
		BuildingsCount   int      `json:"buildings_count"`
		VerifiedFraction *float64 `json:"verified_fraction"`
		DataClass        string   `json:"data_class"`
	}
	_ = json.Unmarshal(rrExec.Body.Bytes(), &execResp)
	if execResp.BuildingsCount != 10 || execResp.VerifiedFraction == nil {
		t.Fatalf("unexpected executive response: %+v", execResp)
	}

	rrMod := doReq(t, mux, "GET", "/api/v1/ml/models", nil, nil)
	if rrMod.Code != http.StatusOK {
		t.Fatalf("ml models failed: %d", rrMod.Code)
	}

	rrPred := doReq(t, mux, "POST", "/api/v1/ml/predict", map[string]any{}, nil)
	if rrPred.Code != http.StatusCreated {
		t.Fatalf("ml predict failed: %d %s", rrPred.Code, rrPred.Body.String())
	}

	if rr := doReq(t, mux, "GET", "/api/v1/ml/forecasts", nil, nil); rr.Code != http.StatusOK {
		t.Fatalf("ml forecasts failed: %d", rr.Code)
	}
}
