package api

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"

	"hydroledger-prototype/platform/accounting"
	"hydroledger-prototype/platform/cityintel"
	"hydroledger-prototype/platform/sensors"
	"hydroledger-prototype/platform/twin"
)

func (h *Handler) listScenarios(w http.ResponseWriter, r *http.Request) {
	if _, err := h.principal(r); err != nil {
		writeErr(w, http.StatusUnauthorized, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"items": twin.ScenarioLibrary, "count": len(twin.ScenarioLibrary)})
}

func (h *Handler) simStart(w http.ResponseWriter, r *http.Request) {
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
		ScenarioID  string            `json:"scenario_id"`
		Seed        int64             `json:"seed"`
		SpeedFactor float64           `json:"speed_factor"`
		AutoStep    bool              `json:"auto_step"`
		Overrides   twin.SimOverrides `json:"overrides"`
	}
	if err := decodeJSON(r, &req); err != nil || req.ScenarioID == "" {
		writeErr(w, http.StatusBadRequest, "scenario_id is required")
		return
	}
	sc, ok := twin.GetScenario(req.ScenarioID)
	if !ok {
		writeErr(w, http.StatusNotFound, "unknown scenario_id")
		return
	}
	runID := newUUID()
	run, err := twin.NewSimulationRun(runID, sc, req.Seed, req.SpeedFactor)
	if err != nil {
		writeErr(w, http.StatusInternalServerError, err.Error())
		return
	}
	run.Overrides = req.Overrides
	run.Start()
	if req.AutoStep {
		for i := 0; i < sc.Steps; i++ {
			run.Step()
		}
	} else {
		run.Step() // execute initial step so live state is immediately observable
	}
	h.Store.mu.Lock()
	h.Store.simRuns[run.ID] = run
	h.Store.activeRunID = run.ID
	h.Store.mu.Unlock()
	h.persistSimRun(r, run)
	writeJSON(w, http.StatusCreated, run)
}

func (h *Handler) getRunFromQuery(r *http.Request) (*twin.SimulationRun, bool) {
	runID := r.URL.Query().Get("run_id")
	h.Store.mu.RLock()
	defer h.Store.mu.RUnlock()
	if runID == "" {
		runID = h.Store.activeRunID
	}
	run, ok := h.Store.simRuns[runID]
	return run, ok
}

func (h *Handler) simPause(w http.ResponseWriter, r *http.Request) {
	if _, err := h.principal(r); err != nil {
		writeErr(w, http.StatusUnauthorized, err.Error())
		return
	}
	run, ok := h.getRunFromQuery(r)
	if !ok {
		writeErr(w, http.StatusNotFound, "simulation run not found")
		return
	}
	run.Pause()
	writeJSON(w, http.StatusOK, run)
}

func (h *Handler) simResume(w http.ResponseWriter, r *http.Request) {
	if _, err := h.principal(r); err != nil {
		writeErr(w, http.StatusUnauthorized, err.Error())
		return
	}
	run, ok := h.getRunFromQuery(r)
	if !ok {
		writeErr(w, http.StatusNotFound, "simulation run not found")
		return
	}
	run.Resume()
	writeJSON(w, http.StatusOK, run)
}

func (h *Handler) simStop(w http.ResponseWriter, r *http.Request) {
	if _, err := h.principal(r); err != nil {
		writeErr(w, http.StatusUnauthorized, err.Error())
		return
	}
	run, ok := h.getRunFromQuery(r)
	if !ok {
		writeErr(w, http.StatusNotFound, "simulation run not found")
		return
	}
	run.Stop()
	writeJSON(w, http.StatusOK, run)
}

func (h *Handler) simStep(w http.ResponseWriter, r *http.Request) {
	if _, err := h.principal(r); err != nil {
		writeErr(w, http.StatusUnauthorized, err.Error())
		return
	}
	run, ok := h.getRunFromQuery(r)
	if !ok {
		writeErr(w, http.StatusNotFound, "simulation run not found")
		return
	}
	steps := 1
	if s := r.URL.Query().Get("steps"); s != "" {
		if v, err := strconv.Atoi(s); err == nil && v > 0 && v <= 24 {
			steps = v
		}
	}
	for i := 0; i < steps; i++ {
		run.Step()
	}
	h.persistSimRun(r, run)
	writeJSON(w, http.StatusOK, run)
}

func (h *Handler) simRuns(w http.ResponseWriter, r *http.Request) {
	if _, err := h.principal(r); err != nil {
		writeErr(w, http.StatusUnauthorized, err.Error())
		return
	}
	h.Store.mu.RLock()
	defer h.Store.mu.RUnlock()
	out := make([]*twin.SimulationRun, 0, len(h.Store.simRuns))
	for _, run := range h.Store.simRuns {
		out = append(out, run)
	}
	writeJSON(w, http.StatusOK, map[string]any{"items": out, "active_run_id": h.Store.activeRunID})
}

func (h *Handler) simEvents(w http.ResponseWriter, r *http.Request) {
	if _, err := h.principal(r); err != nil {
		writeErr(w, http.StatusUnauthorized, err.Error())
		return
	}
	run, ok := h.getRunFromQuery(r)
	if !ok {
		writeJSON(w, http.StatusOK, map[string]any{"items": []twin.SimEvent{}, "count": 0})
		return
	}
	limit := parseLimit(r, 100, 500)
	events := run.Events
	if len(events) > limit {
		events = events[len(events)-limit:]
	}
	writeJSON(w, http.StatusOK, map[string]any{"items": events, "count": len(events), "run_id": run.ID})
}

func (h *Handler) simEvaluate(w http.ResponseWriter, r *http.Request) {
	if _, err := h.principal(r); err != nil {
		writeErr(w, http.StatusUnauthorized, err.Error())
		return
	}
	run, ok := h.getRunFromQuery(r)
	if !ok {
		writeErr(w, http.StatusNotFound, "simulation run not found")
		return
	}
	rep := twin.EvaluateRun(run)
	h.Store.mu.Lock()
	h.Store.evaluations[run.ID] = rep
	h.Store.mu.Unlock()
	if h.Store.DB != nil {
		_, _ = h.Store.DB.ExecContext(r.Context(),
			`INSERT INTO simulation_evaluations (run_id, scenario_id, true_positives, true_negatives, false_positives, false_negatives, precision_score, recall_score, f1_score, false_acceptance_rate, false_quarantine_rate, mean_measurement_error_litres, data_completeness, avg_verification_latency_ms, scenario_success_rate, evaluated_at)
			 VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13,$14,$15,$16)
			 ON CONFLICT (run_id) DO UPDATE SET true_positives=EXCLUDED.true_positives, precision_score=EXCLUDED.precision_score, recall_score=EXCLUDED.recall_score, f1_score=EXCLUDED.f1_score, evaluated_at=EXCLUDED.evaluated_at`,
			rep.RunID, rep.ScenarioID, rep.TruePositives, rep.TrueNegatives, rep.FalsePositives, rep.FalseNegatives,
			rep.Precision, rep.Recall, rep.F1Score, rep.FalseAcceptanceRate, rep.FalseQuarantineRate,
			rep.MeanMeasurementErrorL, rep.DataCompleteness, rep.AvgVerificationLatencyMs, rep.ScenarioSuccessRate, rep.EvaluatedAt)
	}
	writeJSON(w, http.StatusOK, rep)
}

func (h *Handler) persistSimRun(r *http.Request, run *twin.SimulationRun) {
	if h.Store.DB == nil || run == nil {
		return
	}
	sc, _ := twin.GetScenario(run.ScenarioID)
	_, _ = h.Store.DB.ExecContext(r.Context(),
		`INSERT INTO simulation_scenarios (id, name, description, category) VALUES ($1,$2,$3,$4) ON CONFLICT (id) DO NOTHING`,
		sc.ID, sc.Name, sc.Description, sc.Category)
	_, _ = h.Store.DB.ExecContext(r.Context(),
		`INSERT INTO simulation_runs (id, scenario_id, seed, speed_factor, status, sim_clock_start, sim_clock_current)
		 VALUES ($1,$2,$3,$4,$5,$6,$7)
		 ON CONFLICT (id) DO UPDATE SET status=EXCLUDED.status, sim_clock_current=EXCLUDED.sim_clock_current`,
		run.ID, run.ScenarioID, run.Seed, run.SpeedFactor, string(run.Status), run.ClockStart, run.ClockNow)
	for _, ev := range run.Events {
		pb, _ := json.Marshal(ev.Payload)
		_, _ = h.Store.DB.ExecContext(r.Context(),
			`INSERT INTO simulation_events (run_id, sim_time, building_id, event_type, payload) VALUES ($1,$2,$3,$4,$5)`,
			run.ID, ev.SimTime, ev.BuildingID, ev.EventType, pb)
	}
}

func (h *Handler) simListEvaluations(w http.ResponseWriter, r *http.Request) {
	if _, err := h.principal(r); err != nil {
		writeErr(w, http.StatusUnauthorized, err.Error())
		return
	}
	h.Store.mu.RLock()
	defer h.Store.mu.RUnlock()
	out := make([]twin.EvaluationReport, 0, len(h.Store.evaluations))
	for _, ev := range h.Store.evaluations {
		out = append(out, ev)
	}
	writeJSON(w, http.StatusOK, map[string]any{"items": out, "count": len(out)})
}

func (h *Handler) simGroundTruth(w http.ResponseWriter, r *http.Request) {
	p, err := h.principal(r)
	if err != nil {
		writeErr(w, http.StatusUnauthorized, err.Error())
		return
	}
	if !p.CanAccessGroundTruth() {
		writeErr(w, http.StatusForbidden, "simulation ground truth is restricted to authorized evaluators and auditors")
		return
	}
	run, ok := h.getRunFromQuery(r)
	if !ok {
		writeErr(w, http.StatusNotFound, "simulation run not found")
		return
	}
	gt := run.GroundTruthSnapshot()
	writeJSON(w, http.StatusOK, map[string]any{"run_id": run.ID, "items": gt, "count": len(gt)})
}

func (h *Handler) buildCityOverview(res int) cityintel.CityOverview {
	now := h.now()
	h.Store.mu.RLock()
	defer h.Store.mu.RUnlock()

	items := make([]cityintel.BuildingContribution, 0, len(h.Store.buildings))
	for _, b := range h.Store.buildings {
		var latestAcc *accounting.WaterAccount
		for i := len(h.Store.accounts) - 1; i >= 0; i-- {
			if h.Store.accounts[i].BuildingID == b.ID {
				acc := h.Store.accounts[i]
				latestAcc = &acc
				break
			}
		}
		var totCap, totStor float64
		for _, tk := range h.Store.tanks {
			if tk.BuildingID == b.ID {
				totCap += tk.CapacityLitres
				for j := len(h.Store.tankLevels) - 1; j >= 0; j-- {
					if h.Store.tankLevels[j].TankID == tk.ID {
						totStor += h.Store.tankLevels[j].VolumeLitres
						break
					}
				}
			}
		}
		var totDev, healthyDev int
		for _, d := range h.Store.devices {
			if d.BuildingID == b.ID {
				totDev++
				dh := h.Store.health[d.ID]
				if sensors.ClassifyHealth(dh, d.RevokedAt != nil, now, 2*time.Hour) == sensors.HealthHealthy {
					healthyDev++
				}
			}
		}
		items = append(items, cityintel.BuildingContribution{
			Building:       b,
			Account:        latestAcc,
			TotalStorageL:  totStor,
			TotalCapacityL: totCap,
			HealthyDevices: healthyDev,
			TotalDevices:   totDev,
			IsReporting:    latestAcc != nil,
		})
	}
	return cityintel.AggregateByH3(items, res, now.Add(-24*time.Hour), now)
}

func (h *Handler) cityOverview(w http.ResponseWriter, r *http.Request) {
	if _, err := h.principal(r); err != nil {
		writeErr(w, http.StatusUnauthorized, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, h.buildCityOverview(9))
}

func (h *Handler) cityWaterIntelligence(w http.ResponseWriter, r *http.Request) {
	if _, err := h.principal(r); err != nil {
		writeErr(w, http.StatusUnauthorized, err.Error())
		return
	}
	res := 9
	if s := r.URL.Query().Get("resolution"); s != "" {
		if v, err := strconv.Atoi(s); err == nil {
			res = v
		}
	}
	writeJSON(w, http.StatusOK, h.buildCityOverview(res))
}

func (h *Handler) cityH3Aggregation(w http.ResponseWriter, r *http.Request) {
	if _, err := h.principal(r); err != nil {
		writeErr(w, http.StatusUnauthorized, err.Error())
		return
	}
	res, err := strconv.Atoi(r.PathValue("resolution"))
	if err != nil || res < 0 || res > 15 {
		writeErr(w, http.StatusBadRequest, "resolution must be between 0 and 15")
		return
	}
	ov := h.buildCityOverview(res)
	writeJSON(w, http.StatusOK, map[string]any{
		"resolution":          res,
		"period_start":        ov.PeriodStart,
		"period_end":          ov.PeriodEnd,
		"data_completeness":   ov.DataCompleteness,
		"coverage_limitation": ov.CoverageLimitation,
		"cells":               ov.Cells,
	})
}

func (h *Handler) buildingReport(w http.ResponseWriter, r *http.Request) {
	p, err := h.principal(r)
	if err != nil {
		writeErr(w, http.StatusUnauthorized, err.Error())
		return
	}
	bldgID := r.PathValue("building_id")
	h.Store.mu.RLock()
	b, ok := h.Store.buildings[bldgID]
	if !ok {
		h.Store.mu.RUnlock()
		writeErr(w, http.StatusNotFound, "building not found")
		return
	}
	if err := p.CheckOrgAccess(b.OrganisationID); err != nil {
		h.Store.mu.RUnlock()
		writeErr(w, http.StatusForbidden, "forbidden")
		return
	}
	var accs []accounting.WaterAccount
	for _, a := range h.Store.accounts {
		if a.BuildingID == bldgID {
			accs = append(accs, a)
		}
	}
	var evs []any
	for _, ev := range h.Store.evidence {
		if ev.BuildingID == bldgID {
			evs = append(evs, ev)
		}
	}
	var maint []sensors.MaintenanceRecord
	for _, m := range h.Store.maintenance {
		if m.BuildingID == bldgID {
			maint = append(maint, m)
		}
	}
	h.Store.mu.RUnlock()

	if strings.ToLower(r.URL.Query().Get("format")) == "csv" {
		w.Header().Set("Content-Type", "text/csv")
		w.Header().Set("Content-Disposition", fmt.Sprintf("attachment; filename=\"varunasetu-%s-report.csv\"", b.ExternalID))
		var sb strings.Builder
		sb.WriteString("period_type,period_start,period_end,opening_l,municipal_l,borewell_l,tanker_l,rainwater_l,total_inflow_l,consumption_l,overflow_l,closing_l,unexplained_diff_l,status,is_simulated\n")
		for _, a := range accs {
			sb.WriteString(fmt.Sprintf("%s,%s,%s,%.4f,%.4f,%.4f,%.4f,%.4f,%.4f,%.4f,%.4f,%.4f,%.4f,%s,%t\n",
				a.PeriodType, a.PeriodStart.Format(time.RFC3339), a.PeriodEnd.Format(time.RFC3339),
				a.OpeningStorageLitres, a.MunicipalInflowLitres, a.BorewellInflowLitres,
				a.TankerInflowLitres, a.RainwaterInflowLitres, a.TotalInflowLitres,
				a.ConsumptionLitres, a.MeasuredOverflowLitres, a.ClosingStorageLitres,
				a.UnexplainedDiffLitres, a.Status, a.IsSimulated))
		}
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(sb.String()))
		return
	}

	writeJSON(w, http.StatusOK, map[string]any{
		"generated_at":    h.now(),
		"building":        b.PublicView(),
		"data_provenance": "distinguishes measured, estimated, and simulated records via is_simulated and verification_decision",
		"water_accounts":  accs,
		"evidence":        evs,
		"maintenance":     maint,
	})
}
