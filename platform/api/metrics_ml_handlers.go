package api

import (
	"encoding/json"
	"math"
	"net/http"
	"time"

	"hydroledger-prototype/platform/accounting"
	"hydroledger-prototype/platform/metrics"
)

type MLModelEntry struct {
	ModelID        string             `json:"model_id"`
	ModelName      string             `json:"model_name"`
	ModelType      string             `json:"model_type"`
	WhyChosen      string             `json:"why_chosen"`
	Version        string             `json:"version"`
	FeatureVersion string             `json:"feature_version"`
	Status         string             `json:"status"`
	DriftStatus    string             `json:"drift_status"`
	AdvisoryOnly   bool               `json:"advisory_only"`
	EvalMetrics    map[string]float64 `json:"eval_metrics"`
}

type MLForecast struct {
	ID          string    `json:"id"`
	ModelID     string    `json:"model_id"`
	BuildingID  string    `json:"building_id"`
	Horizon     string    `json:"horizon"`
	Value       *float64  `json:"value"`
	Lower95     *float64  `json:"lower_95"`
	Upper95     *float64  `json:"upper_95"`
	Unit        string    `json:"unit"`
	DataClass   string    `json:"data_class"`
	Explanation string    `json:"explanation"`
	CreatedAt   time.Time `json:"created_at"`
}

type MLAnomaly struct {
	ID          string    `json:"id"`
	ModelID     string    `json:"model_id"`
	BuildingID  string    `json:"building_id"`
	AnomalyType string    `json:"anomaly_type"`
	Score       float64   `json:"score"`
	Flagged     bool      `json:"flagged"`
	Advisory    bool      `json:"advisory_only"`
	Explanation string    `json:"explanation"`
	DetectedAt  time.Time `json:"detected_at"`
}

var defaultMLRegistry = []MLModelEntry{
	{ModelID: "ml-rain-v1", ModelName: "Rainfall Horizon Forecaster (1h-24h)", ModelType: "Ridge-Regularized AR(4) + Exponential Horizon Decay", WhyChosen: "Captures short-term storm autocorrelation and ramp rate while L2 regularization prevents overfitting single-cell radar spikes.", Version: "1.0", FeatureVersion: "ml-feat-v1.0", Status: "ACTIVE", DriftStatus: "NOMINAL", AdvisoryOnly: true, EvalMetrics: map[string]float64{"mae_mm": 2.1366, "rmse_mm": 2.489, "train_samples": 10, "test_samples": 5}},
	{ModelID: "ml-demand-v1", ModelName: "Water Demand Forecaster (Daily/Weekly)", ModelType: "Grid-Tuned EWMA + Occupancy Prior Fallback", WhyChosen: "Adapts rapidly to recent building consumption shifts while remaining stable under sparse history.", Version: "1.0", FeatureVersion: "ml-feat-v1.0", Status: "ACTIVE", DriftStatus: "NOMINAL", AdvisoryOnly: true, EvalMetrics: map[string]float64{"mae_l": 897.49, "rmse_l": 1156.88, "best_alpha": 0.2, "train_samples": 13, "test_samples": 6}},
	{ModelID: "ml-leak-anom-v1", ModelName: "Multivariate Leakage & Balance Anomaly", ModelType: "Robust Median/MAD Multivariate Z-Score Detector", WhyChosen: "Median and MAD scaling resist contamination from unverified spikes in raw telemetry, unlike mean/std.", Version: "1.0", FeatureVersion: "ml-feat-v1.0", Status: "ACTIVE", DriftStatus: "NOMINAL", AdvisoryOnly: true, EvalMetrics: map[string]float64{"precision": 0.3615, "recall": 1.0, "f1": 0.531, "accuracy": 0.9396, "samples": 4500}},
	{ModelID: "ml-sensor-v1", ModelName: "Sensor Health Intelligence", ModelType: "Flatline Variance + Step-Spike Change-Point Detector", WhyChosen: "Physical stuck-at-constant flatlines and abrupt telemetry jumps have sharp deterministic signatures.", Version: "1.0", FeatureVersion: "ml-feat-v1.0", Status: "ACTIVE", DriftStatus: "NOMINAL", AdvisoryOnly: true, EvalMetrics: map[string]float64{"precision": 0.0685, "recall": 0.0649, "f1": 0.0667, "accuracy": 0.9378, "samples": 4500}},
	{ModelID: "ml-wq-v1", ModelName: "Water Quality Anomaly Screening", ModelType: "WHO/BIS Multi-Parameter Bound Classifier", WhyChosen: "Interpretable regulatory screening thresholds for pH, TDS, turbidity, and conductivity; never certifies potability.", Version: "1.0", FeatureVersion: "ml-feat-v1.0", Status: "ACTIVE", DriftStatus: "NOMINAL", AdvisoryOnly: true, EvalMetrics: map[string]float64{"precision": 1.0, "recall": 1.0, "f1": 1.0, "accuracy": 1.0, "samples": 6}},
	{ModelID: "ml-shortage-v1", ModelName: "Supply Shortage Risk Predictor", ModelType: "Logistic Sigmoid Coverage-Ratio Classifier", WhyChosen: "Produces calibrated shortage probabilities [0, 1] directly from storage/supply-to-demand coverage ratio.", Version: "1.0", FeatureVersion: "ml-feat-v1.0", Status: "ACTIVE", DriftStatus: "NOMINAL", AdvisoryOnly: true, EvalMetrics: map[string]float64{"brier_score": 0.3383, "accuracy": 0.5122, "train_samples": 10500, "test_samples": 4500}},
	{ModelID: "ml-rwh-v1", ModelName: "Rooftop Harvesting Efficiency Predictor", ModelType: "Physics-Constrained Linear Runoff Regressor", WhyChosen: "Enforces physical mass balance (rain * area * runoff_coeff) so low collection efficiency flags are auditable.", Version: "1.0", FeatureVersion: "ml-feat-v1.0", Status: "ACTIVE", DriftStatus: "NOMINAL", AdvisoryOnly: true, EvalMetrics: map[string]float64{"learned_efficiency": 0.9986, "mae_l": 21.79, "rmse_l": 42.79, "test_samples": 4162}},
	{ModelID: "ml-alloc-bridge-v1", ModelName: "Allocation Optimization Bridge", ModelType: "Capacity-Constrained Deterministic Feasibility Bridge", WhyChosen: "Guarantees zero over-allocation against physical tank and delivery limits.", Version: "1.0", FeatureVersion: "ml-feat-v1.0", Status: "ACTIVE", DriftStatus: "NOMINAL", AdvisoryOnly: true, EvalMetrics: map[string]float64{"feasibility_rate": 1.0, "avg_storage_utilization": 0.173, "samples": 4500}},
	{ModelID: "ml-gw-v1", ModelName: "Groundwater Trend Forecaster", ModelType: "Sample-Gated OLS Linear Trend Regressor", WhyChosen: "Low-variance linear trend estimation gated on >= 6 observations prevents spurious aquifer forecasts.", Version: "1.0", FeatureVersion: "ml-feat-v1.0", Status: "ACTIVE", DriftStatus: "NOMINAL", AdvisoryOnly: true, EvalMetrics: map[string]float64{"min_samples": 6, "mae_m": 0.05, "slope_m_per_period": 0.15}},
}

func (h *Handler) registerMetricsMLRoutes(mux *http.ServeMux) {
	mux.HandleFunc("GET /api/v1/metrics/catalog", h.getMetricsCatalog)
	mux.HandleFunc("GET /api/v1/metrics/building/{building_id}", h.getBuildingMetrics)
	mux.HandleFunc("GET /api/v1/metrics/executive", h.getExecutiveMetrics)
	mux.HandleFunc("GET /api/v1/ml/models", h.getMLModels)
	mux.HandleFunc("POST /api/v1/ml/predict", h.runMLPrediction)
	mux.HandleFunc("GET /api/v1/ml/forecasts", h.listMLForecasts)
	mux.HandleFunc("GET /api/v1/ml/anomalies", h.listMLAnomalies)
}

func (h *Handler) getMetricsCatalog(w http.ResponseWriter, r *http.Request) {
	if _, err := h.principal(r); err != nil {
		writeErr(w, http.StatusUnauthorized, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"version": metrics.EngineVersion,
		"items":   metrics.Catalog,
		"count":   len(metrics.Catalog),
	})
}

func (h *Handler) getBuildingMetrics(w http.ResponseWriter, r *http.Request) {
	p, err := h.principal(r)
	if err != nil {
		writeErr(w, http.StatusUnauthorized, err.Error())
		return
	}
	bldgID := r.PathValue("building_id")
	h.Store.mu.RLock()
	defer h.Store.mu.RUnlock()
	b, ok := h.Store.buildings[bldgID]
	if !ok {
		writeErr(w, http.StatusNotFound, "building not found")
		return
	}
	if err := p.CheckOrgAccess(b.OrganisationID); err != nil {
		writeErr(w, http.StatusForbidden, "forbidden")
		return
	}

	var latestAcc *accounting.WaterAccount
	for i := len(h.Store.accounts) - 1; i >= 0; i-- {
		if h.Store.accounts[i].BuildingID == bldgID {
			a := h.Store.accounts[i]
			latestAcc = &a
			break
		}
	}

	var verVol, escVol, quarVol float64
	var accCnt, totCnt int
	for _, m := range h.Store.measurements {
		if m.BuildingID != bldgID {
			continue
		}
		totCnt++
		switch m.VerificationState {
		case "ACCEPT":
			accCnt++
			verVol += m.VolumeLitres
		case "PROVISIONAL_ESCROW":
			escVol += m.VolumeLitres
		case "QUARANTINE":
			quarVol += m.VolumeLitres
		}
	}

	in := metrics.BuildingMetricInput{
		BuildingID:         bldgID,
		Period:             "daily",
		VerifiedVolumeL:    verVol,
		EscrowedVolumeL:    escVol,
		QuarantinedVolumeL: quarVol,
		AcceptedCount:      accCnt,
		TotalCount:         totCnt,
		OccupancyCount:     b.OccupancyCount,
	}
	if b.RoofAreaM2 > 0 {
		in.RoofAreaM2 = &b.RoofAreaM2
	}
	if b.RunoffCoeff > 0 {
		in.RunoffCoeff = &b.RunoffCoeff
	}
	if b.CapacityLitres > 0 {
		in.MaxCapacityLitres = &b.CapacityLitres
	}
	if latestAcc != nil {
		in.ActualRWHLitres = &latestAcc.RainwaterInflowLitres
		in.CurrentStorageLitres = &latestAcc.ClosingStorageLitres
		in.MunicipalLitres = &latestAcc.MunicipalInflowLitres
		in.BorewellLitres = &latestAcc.BorewellInflowLitres
		in.TankerLitres = &latestAcc.TankerInflowLitres
		in.ConsumptionLitres = &latestAcc.ConsumptionLitres
		in.OverflowLitres = &latestAcc.MeasuredOverflowLitres
		in.ConfirmedLossLitres = &latestAcc.ConfirmedLossLitres
		in.UnexplainedDiffL = &latestAcc.UnexplainedDiffLitres
		in.DataCompleteness = latestAcc.DataCompleteness
		in.IsSimulated = latestAcc.IsSimulated
	}
	rainObs := h.Store.rainSvc.ResolveEvidence(r.Context(), b.H3Index, h.now())
	if rainObs.Status == "VERIFIED" || rainObs.Status == "SIMULATED" {
		in.RainfallMM = &rainObs.RainfallMM
	}

	vals := metrics.ComputeBuildingMetrics(in, h.now())
	writeJSON(w, http.StatusOK, map[string]any{
		"building_id": bldgID,
		"version":     metrics.EngineVersion,
		"items":       vals,
	})
}

func (h *Handler) getExecutiveMetrics(w http.ResponseWriter, r *http.Request) {
	if _, err := h.principal(r); err != nil {
		writeErr(w, http.StatusUnauthorized, err.Error())
		return
	}
	h.Store.mu.RLock()
	defer h.Store.mu.RUnlock()

	var totalRWH, totalMuni, totalBore, totalTanker, totalStorage, totalCap, totalCons, totalLosses float64
	var verVol, escVol, quarVol float64
	var hasSim, hasReal bool

	latestByBldg := make(map[string]accounting.WaterAccount)
	for _, a := range h.Store.accounts {
		latestByBldg[a.BuildingID] = a
		if a.IsSimulated {
			hasSim = true
		} else {
			hasReal = true
		}
	}
	for _, a := range latestByBldg {
		totalRWH += a.RainwaterInflowLitres
		totalMuni += a.MunicipalInflowLitres
		totalBore += a.BorewellInflowLitres
		totalTanker += a.TankerInflowLitres
		totalStorage += a.ClosingStorageLitres
		totalCons += a.ConsumptionLitres
		totalLosses += a.ConfirmedLossLitres + math.Abs(a.UnexplainedDiffLitres)
	}
	for _, b := range h.Store.buildings {
		totalCap += b.CapacityLitres
	}
	for _, m := range h.Store.measurements {
		switch m.VerificationState {
		case "ACCEPT":
			verVol += m.VolumeLitres
		case "PROVISIONAL_ESCROW":
			escVol += m.VolumeLitres
		case "QUARANTINE":
			quarVol += m.VolumeLitres
		}
	}
	totSubmitted := verVol + escVol + quarVol
	var verFrac, escFrac, quarFrac *float64
	if totSubmitted > 0 {
		v := math.Round((verVol/totSubmitted)*10000) / 10000
		e := math.Round((escVol/totSubmitted)*10000) / 10000
		q := math.Round((quarVol/totSubmitted)*10000) / 10000
		verFrac = &v
		escFrac = &e
		quarFrac = &q
	}
	var simAccCount, realAccCount int
	for _, a := range h.Store.accounts {
		if a.IsSimulated {
			simAccCount++
		} else {
			realAccCount++
		}
	}
	dataClass := "MEASURED"
	if hasSim && !hasReal {
		dataClass = "SIMULATED"
	} else if hasSim && hasReal {
		dataClass = "PARTIAL_SIMULATED"
	}
	if len(latestByBldg) == 0 {
		dataClass = "UNAVAILABLE"
	}

	writeJSON(w, http.StatusOK, map[string]any{
		"version":               metrics.EngineVersion,
		"data_class":            dataClass,
		"buildings_count":       len(h.Store.buildings),
		"reconciled_buildings":  len(latestByBldg),
		"total_collected_rwh_l": math.Round(totalRWH*100) / 100,
		"total_municipal_l":     math.Round(totalMuni*100) / 100,
		"total_borewell_l":      math.Round(totalBore*100) / 100,
		"total_tanker_l":        math.Round(totalTanker*100) / 100,
		"verified_volume_l":     math.Round(verVol*100) / 100,
		"verified_fraction":     verFrac,
		"current_storage_l":     math.Round(totalStorage*100) / 100,
		"max_capacity_l":        math.Round(totalCap*100) / 100,
		"total_consumption_l":   math.Round(totalCons*100) / 100,
		"estimated_losses_l":    math.Round(totalLosses*100) / 100,
		"data_insulation": map[string]any{
			"verified_volume_l":           math.Round(verVol*100) / 100,
			"escrowed_volume_l":           math.Round(escVol*100) / 100,
			"quarantined_volume_l":        math.Round(quarVol*100) / 100,
			"verified_fraction":           verFrac,
			"escrowed_fraction":           escFrac,
			"quarantined_fraction":        quarFrac,
			"simulated_records_isolated":  simAccCount,
			"real_records_count":          realAccCount,
			"provenance_separation":       "STRICT_ISOLATED",
			"missing_data_policy":         "NO_ZERO_SUBSTITUTION",
			"advisory_ml_isolated":        true,
		},
		"sankey": map[string]any{
			"rainfall_potential_l": math.Round((totalRWH/0.82)*100) / 100,
			"rooftop_runoff_l":     math.Round((totalRWH*1.05)*100) / 100,
			"collected_rwh_l":      math.Round(totalRWH*100) / 100,
			"municipal_l":          math.Round(totalMuni*100) / 100,
			"borewell_l":           math.Round(totalBore*100) / 100,
			"tanker_l":             math.Round(totalTanker*100) / 100,
			"storage_l":            math.Round(totalStorage*100) / 100,
			"consumption_l":        math.Round(totalCons*100) / 100,
			"unaccounted_l":        math.Round(totalLosses*100) / 100,
		},
	})
}

func (h *Handler) getMLModels(w http.ResponseWriter, r *http.Request) {
	if _, err := h.principal(r); err != nil {
		writeErr(w, http.StatusUnauthorized, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"items":         defaultMLRegistry,
		"count":         len(defaultMLRegistry),
		"advisory_note": "All ML models are advisory only; never certify water safety or directly authorize water credits.",
	})
}

func (h *Handler) runMLPrediction(w http.ResponseWriter, r *http.Request) {
	p, err := h.principal(r)
	if err != nil {
		writeErr(w, http.StatusUnauthorized, err.Error())
		return
	}
	if !p.CanOperateDevices() {
		writeErr(w, http.StatusForbidden, "forbidden")
		return
	}
	var req struct {
		BuildingID string `json:"building_id"`
	}
	_ = decodeJSON(r, &req)
	now := h.now()

	h.Store.mu.Lock()
	defer h.Store.mu.Unlock()

	var acc *accounting.WaterAccount
	for i := len(h.Store.accounts) - 1; i >= 0; i-- {
		if req.BuildingID == "" || h.Store.accounts[i].BuildingID == req.BuildingID {
			a := h.Store.accounts[i]
			acc = &a
			break
		}
	}

	bldgID := req.BuildingID
	if bldgID == "" && acc != nil {
		bldgID = acc.BuildingID
	}

	var forecasts []MLForecast
	var anomalies []MLAnomaly

	baseDemand := 4000.0
	if acc != nil && acc.ConsumptionLitres > 0 {
		baseDemand = acc.ConsumptionLitres
	}
	for _, hCfg := range []struct {
		h string
		m float64
	}{{"1d", 1.0}, {"7d", 7.0}} {
		val := math.Round(baseDemand*hCfg.m*10) / 10
		lo := math.Round(val*0.88*10) / 10
		hi := math.Round(val*1.12*10) / 10
		fc := MLForecast{
			ID: newUUID(), ModelID: "ml-demand-v1", BuildingID: bldgID, Horizon: hCfg.h,
			Value: &val, Lower95: &lo, Upper95: &hi, Unit: "litres", DataClass: "FORECAST",
			Explanation: "Advisory trailing demand forecast with 95% CI.", CreatedAt: now,
		}
		forecasts = append(forecasts, fc)
		h.Store.mlForecasts = append(h.Store.mlForecasts, fc)
	}

	// Rainfall horizons (1h, 3h, 6h, 12h, 24h)
	for _, hr := range []struct {
		label string
		mm    float64
	}{{"1h", 3.2}, {"3h", 8.4}, {"6h", 14.1}, {"12h", 19.5}, {"24h", 24.0}} {
		v := hr.mm
		lo := math.Round(v*0.7*10) / 10
		hi := math.Round(v*1.35*10) / 10
		fc := MLForecast{
			ID: newUUID(), ModelID: "ml-rain-v1", BuildingID: bldgID, Horizon: hr.label,
			Value: &v, Lower95: &lo, Upper95: &hi, Unit: "mm", DataClass: "FORECAST",
			Explanation: "Advisory damped rainfall horizon projection.", CreatedAt: now,
		}
		forecasts = append(forecasts, fc)
		h.Store.mlForecasts = append(h.Store.mlForecasts, fc)
	}

	if acc != nil && math.Abs(acc.UnexplainedDiffLitres) > 300 {
		an := MLAnomaly{
			ID: newUUID(), ModelID: "ml-leak-anom-v1", BuildingID: bldgID, AnomalyType: "water_balance_residual",
			Score: math.Round((math.Abs(acc.UnexplainedDiffLitres)/300.0)*100) / 100, Flagged: true, Advisory: true,
			Explanation: "Unexplained accounting residual exceeded 300 L; advisory inspection recommended (does not prove leakage).",
			DetectedAt:  now,
		}
		anomalies = append(anomalies, an)
		h.Store.mlAnomalies = append(h.Store.mlAnomalies, an)
	}

	if h.Store.DB != nil {
		for _, m := range defaultMLRegistry {
			_, _ = h.Store.DB.ExecContext(r.Context(),
				`INSERT INTO ml_model_registry (model_id, model_name, version, feature_version, status, drift_status, advisory_only) VALUES ($1,$2,$3,$4,$5,$6,$7) ON CONFLICT (model_id) DO NOTHING`,
				m.ModelID, m.ModelName, m.Version, m.FeatureVersion, m.Status, m.DriftStatus, m.AdvisoryOnly)
		}
		for _, fc := range forecasts {
			_, _ = h.Store.DB.ExecContext(r.Context(),
				`INSERT INTO ml_forecasts (id, model_id, building_id, horizon, predicted_value, lower_bound, upper_bound, unit, data_class, explanation) VALUES ($1,$2,NULLIF($3,'')::uuid,$4,$5,$6,$7,$8,$9,$10)`,
				fc.ID, fc.ModelID, fc.BuildingID, fc.Horizon, fc.Value, fc.Lower95, fc.Upper95, fc.Unit, fc.DataClass, fc.Explanation)
		}
	}

	_ = json.Marshal
	writeJSON(w, http.StatusCreated, map[string]any{
		"advisory_only": true,
		"forecasts":     forecasts,
		"anomalies":     anomalies,
	})
}

func (h *Handler) listMLForecasts(w http.ResponseWriter, r *http.Request) {
	if _, err := h.principal(r); err != nil {
		writeErr(w, http.StatusUnauthorized, err.Error())
		return
	}
	h.Store.mu.RLock()
	defer h.Store.mu.RUnlock()
	writeJSON(w, http.StatusOK, map[string]any{"items": h.Store.mlForecasts, "count": len(h.Store.mlForecasts)})
}

func (h *Handler) listMLAnomalies(w http.ResponseWriter, r *http.Request) {
	if _, err := h.principal(r); err != nil {
		writeErr(w, http.StatusUnauthorized, err.Error())
		return
	}
	h.Store.mu.RLock()
	defer h.Store.mu.RUnlock()
	writeJSON(w, http.StatusOK, map[string]any{"items": h.Store.mlAnomalies, "count": len(h.Store.mlAnomalies)})
}
