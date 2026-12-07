package api

import (
	"crypto/ed25519"
	"encoding/base64"
	"net"
	"net/http"
	"sync"
	"sync/atomic"
	"time"

	"hydroledger-prototype/ledger"
	"hydroledger-prototype/platform/quality"
	"hydroledger-prototype/platform/rainfall"
	"hydroledger-prototype/platform/reputation"
	"hydroledger-prototype/platform/witness"
)

func (h *Handler) registerHardeningRoutes(mux *http.ServeMux) {
	// Independent Rainfall Ingestion
	mux.HandleFunc("POST /api/v1/rainfall/stations", h.registerRainStation)
	mux.HandleFunc("GET /api/v1/rainfall/stations", h.listRainStations)
	mux.HandleFunc("POST /api/v1/rainfall/observations", h.recordRainObservation)
	mux.HandleFunc("GET /api/v1/rainfall/evidence/{h3_index}", h.resolveRainEvidence)

	// Device Reputation & Key Rotation
	mux.HandleFunc("GET /api/v1/devices/{device_id}/reputation", h.getDeviceReputation)
	mux.HandleFunc("POST /api/v1/devices/{device_id}/rotate-key", h.rotateDeviceKey)

	// Water Quality
	mux.HandleFunc("POST /api/v1/quality", h.recordWaterQuality)
	mux.HandleFunc("GET /api/v1/quality/{building_id}", h.listWaterQuality)

	// Audit Ledger Verification & External Witness
	mux.HandleFunc("POST /api/v1/ledger/checkpoint", h.publishLedgerCheckpoint)
	mux.HandleFunc("POST /api/v1/ledger/verify", h.verifyAuditLedger)

	// Evidence Lineage & KPIs & Ops
	mux.HandleFunc("GET /api/v1/buildings/{building_id}/lineage", h.getBuildingLineage)
	mux.HandleFunc("GET /api/v1/kpis", h.getKPIs)
	mux.HandleFunc("GET /readyz", h.readyz)
	mux.HandleFunc("GET /metrics", h.metrics)
}

func (h *Handler) registerRainStation(w http.ResponseWriter, r *http.Request) {
	p, err := h.principal(r)
	if err != nil {
		writeErr(w, http.StatusUnauthorized, err.Error())
		return
	}
	if !p.CanOperateDevices() {
		writeErr(w, http.StatusForbidden, "forbidden")
		return
	}
	var st rainfall.RainGaugeStation
	if err := decodeJSON(r, &st); err != nil {
		writeErr(w, http.StatusBadRequest, "invalid JSON")
		return
	}
	st.RegisteredAt = h.now()
	if err := h.Store.rainSvc.RegisterStation(st); err != nil {
		writeErr(w, http.StatusBadRequest, err.Error())
		return
	}
	writeJSON(w, http.StatusCreated, st)
}

func (h *Handler) listRainStations(w http.ResponseWriter, r *http.Request) {
	if _, err := h.principal(r); err != nil {
		writeErr(w, http.StatusUnauthorized, err.Error())
		return
	}
	items := h.Store.rainSvc.ListStations()
	writeJSON(w, http.StatusOK, map[string]any{"items": items, "count": len(items)})
}

func (h *Handler) recordRainObservation(w http.ResponseWriter, r *http.Request) {
	p, err := h.principal(r)
	if err != nil {
		writeErr(w, http.StatusUnauthorized, err.Error())
		return
	}
	if !p.CanOperateDevices() {
		writeErr(w, http.StatusForbidden, "forbidden")
		return
	}
	var obs rainfall.Observation
	if err := decodeJSON(r, &obs); err != nil {
		writeErr(w, http.StatusBadRequest, "invalid JSON")
		return
	}
	obs.ID = newUUID()
	obs.RetrievedAt = h.now()
	if obs.ObservedAt.IsZero() {
		obs.ObservedAt = obs.RetrievedAt
	}
	if err := h.Store.rainSvc.RecordStationObservation(obs); err != nil {
		writeErr(w, http.StatusBadRequest, err.Error())
		return
	}
	writeJSON(w, http.StatusCreated, obs)
}

func (h *Handler) resolveRainEvidence(w http.ResponseWriter, r *http.Request) {
	if _, err := h.principal(r); err != nil {
		writeErr(w, http.StatusUnauthorized, err.Error())
		return
	}
	obs := h.Store.rainSvc.ResolveEvidence(r.Context(), r.PathValue("h3_index"), h.now())
	writeJSON(w, http.StatusOK, obs)
}

func (h *Handler) getDeviceReputation(w http.ResponseWriter, r *http.Request) {
	if _, err := h.principal(r); err != nil {
		writeErr(w, http.StatusUnauthorized, err.Error())
		return
	}
	rec := h.Store.repReg.Get(r.PathValue("device_id"))
	writeJSON(w, http.StatusOK, rec)
}

func (h *Handler) rotateDeviceKey(w http.ResponseWriter, r *http.Request) {
	p, err := h.principal(r)
	if err != nil {
		writeErr(w, http.StatusUnauthorized, err.Error())
		return
	}
	if !p.CanOperateDevices() {
		writeErr(w, http.StatusForbidden, "forbidden")
		return
	}
	devID := r.PathValue("device_id")
	var req struct {
		NewPublicKeyB64 string `json:"new_public_key_base64"`
	}
	if err := decodeJSON(r, &req); err != nil {
		writeErr(w, http.StatusBadRequest, "invalid JSON")
		return
	}
	pub, err := base64.StdEncoding.DecodeString(req.NewPublicKeyB64)
	if err != nil || len(pub) != ed25519.PublicKeySize {
		writeErr(w, http.StatusBadRequest, "new_public_key_base64 must be 32-byte Ed25519 key")
		return
	}
	h.Store.mu.Lock()
	defer h.Store.mu.Unlock()
	dev, ok := h.Store.devices[devID]
	if !ok {
		writeErr(w, http.StatusNotFound, "device not found")
		return
	}
	if err := p.CheckOrgAccess(dev.OrganisationID); err != nil {
		writeErr(w, http.StatusForbidden, "forbidden")
		return
	}
	dev.PublicKeyB64 = req.NewPublicKeyB64
	h.Store.devices[devID] = dev
	if h.Store.DB != nil {
		_, _ = h.Store.DB.ExecContext(r.Context(), `UPDATE device SET public_key=$2 WHERE id=$1`, devID, pub)
	}
	writeJSON(w, http.StatusOK, dev)
}

func (h *Handler) recordWaterQuality(w http.ResponseWriter, r *http.Request) {
	p, err := h.principal(r)
	if err != nil {
		writeErr(w, http.StatusUnauthorized, err.Error())
		return
	}
	if !p.CanOperateDevices() {
		writeErr(w, http.StatusForbidden, "forbidden")
		return
	}
	var qr quality.QualityReading
	if err := decodeJSON(r, &qr); err != nil || qr.BuildingID == "" {
		writeErr(w, http.StatusBadRequest, "building_id and quality metrics are required")
		return
	}
	qr.ID = newUUID()
	if qr.ObservedAt.IsZero() {
		qr.ObservedAt = h.now()
	}
	if qr.EvidenceLevel == "" {
		qr.EvidenceLevel = quality.LevelSensorScreened
	}
	pol := quality.EvaluatePolicy(qr)
	h.Store.mu.Lock()
	h.Store.qualityReadings = append(h.Store.qualityReadings, qr)
	h.Store.mu.Unlock()
	writeJSON(w, http.StatusCreated, map[string]any{"reading": qr, "policy": pol})
}

func (h *Handler) listWaterQuality(w http.ResponseWriter, r *http.Request) {
	if _, err := h.principal(r); err != nil {
		writeErr(w, http.StatusUnauthorized, err.Error())
		return
	}
	bldgID := r.PathValue("building_id")
	h.Store.mu.RLock()
	defer h.Store.mu.RUnlock()
	var out []quality.QualityReading
	for _, q := range h.Store.qualityReadings {
		if q.BuildingID == bldgID {
			out = append(out, q)
		}
	}
	writeJSON(w, http.StatusOK, map[string]any{"items": out, "count": len(out)})
}

func (h *Handler) publishLedgerCheckpoint(w http.ResponseWriter, r *http.Request) {
	p, err := h.principal(r)
	if err != nil {
		writeErr(w, http.StatusUnauthorized, err.Error())
		return
	}
	if !p.CanReadAudit() {
		writeErr(w, http.StatusForbidden, "forbidden")
		return
	}
	h.Store.mu.Lock()
	defer h.Store.mu.Unlock()
	headSeq := int64(len(h.Store.auditLedger.Entries()) - 1)
	headHash := "0000000000000000000000000000000000000000000000000000000000000000"
	if entries := h.Store.auditLedger.Entries(); len(entries) > 0 {
		headHash = entries[len(entries)-1].Hash
	}
	cp, err := witness.SignAndPublish(r.Context(), h.Store.kmsSigner, h.Store.witness, headSeq, headHash, h.now())
	if err != nil {
		writeErr(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusCreated, cp)
}

func (h *Handler) verifyAuditLedger(w http.ResponseWriter, r *http.Request) {
	if _, err := h.principal(r); err != nil {
		writeErr(w, http.StatusUnauthorized, err.Error())
		return
	}
	h.Store.mu.RLock()
	err := h.Store.auditLedger.Verify()
	entries := h.Store.auditLedger.Entries()
	h.Store.mu.RUnlock()

	var witnessErr error
	if cp, werr := h.Store.witness.Latest(r.Context()); werr == nil && int(cp.Seq) >= 0 && int(cp.Seq) < len(entries) {
		witnessErr = witness.VerifyConsistency(entries[cp.Seq].Hash, cp)
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"chain_valid":     err == nil,
		"witness_valid":   witnessErr == nil,
		"entries_checked": len(entries),
		"chain_error":     errString(err),
		"witness_error":   errString(witnessErr),
		"trust_note":      "Hash chain detects tampering relative to a trusted head or external witness; it does not prevent privileged historical rewrites without external witnessing.",
	})
}

func (h *Handler) getBuildingLineage(w http.ResponseWriter, r *http.Request) {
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
	var devs, meas, evs, accs, surp, txs int
	for _, d := range h.Store.devices {
		if d.BuildingID == bldgID {
			devs++
		}
	}
	for _, m := range h.Store.measurements {
		if m.BuildingID == bldgID {
			meas++
		}
	}
	for _, e := range h.Store.evidence {
		if e.BuildingID == bldgID {
			evs++
		}
	}
	for _, a := range h.Store.accounts {
		if a.BuildingID == bldgID {
			accs++
		}
	}
	for _, s := range h.Store.surplusOffers {
		if s.BuildingID == bldgID {
			surp++
		}
	}
	for _, tx := range h.Store.creditLedger.ListTransactions() {
		if tx.DestinationAccountID == bldgID || tx.SourceAccountID == bldgID {
			txs++
		}
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"building_id": bldgID,
		"lineage_chain": []string{
			"Device", "Measurement", "Verification", "WaterAccount", "EligibleSurplus", "CreditOrTransfer",
		},
		"counts": map[string]int{
			"devices":            devs,
			"measurements":       meas,
			"evidence_records":   evs,
			"water_accounts":     accs,
			"surplus_offers":     surp,
			"credit_transactions": txs,
		},
	})
}

func (h *Handler) getKPIs(w http.ResponseWriter, r *http.Request) {
	if _, err := h.principal(r); err != nil {
		writeErr(w, http.StatusUnauthorized, err.Error())
		return
	}
	h.Store.mu.RLock()
	defer h.Store.mu.RUnlock()
	var totalMeas, accMeas, completeAcc, totalAcc int
	var totalRWH, totalDiff float64
	for _, m := range h.Store.measurements {
		totalMeas++
		if m.VerificationState == "ACCEPT" {
			accMeas++
			if m.SourceType == "rainwater" {
				totalRWH += m.VolumeLitres
			}
		}
	}
	for _, a := range h.Store.accounts {
		totalAcc++
		if a.Status == "COMPLETE" {
			completeAcc++
		}
		totalDiff += a.UnexplainedDiffLitres
	}
	creditTxs := h.Store.creditLedger.ListTransactions()
	writeJSON(w, http.StatusOK, map[string]any{
		"window": "all_recorded_persisted_state",
		"verification": map[string]any{
			"acceptance_rate": map[string]any{
				"numerator": accMeas, "denominator": totalMeas,
				"value": safeRate(accMeas, totalMeas), "provenance": "observed_measurements",
			},
		},
		"accounting": map[string]any{
			"reconciliation_completeness": map[string]any{
				"numerator": completeAcc, "denominator": totalAcc,
				"value": safeRate(completeAcc, totalAcc), "provenance": "water_accounts",
			},
			"total_unexplained_diff_litres": totalDiff,
		},
		"water_management": map[string]any{
			"verified_rainwater_collected_litres": totalRWH,
		},
		"credits": map[string]any{
			"transaction_count": len(creditTxs),
			"ledger_valid":      h.Store.creditLedger.Verify() == nil,
		},
	})
}

func (h *Handler) readyz(w http.ResponseWriter, r *http.Request) {
	if h.Store.DB != nil {
		if err := h.Store.DB.PingContext(r.Context()); err != nil {
			writeErr(w, http.StatusServiceUnavailable, "database not ready")
			return
		}
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "ready"})
}

var totalRequests atomic.Int64

func (h *Handler) metrics(w http.ResponseWriter, _ *http.Request) {
	totalRequests.Add(1)
	h.Store.mu.RLock()
	bCount := len(h.Store.buildings)
	mCount := len(h.Store.measurements)
	h.Store.mu.RUnlock()
	writeJSON(w, http.StatusOK, map[string]any{
		"http_requests_total": totalRequests.Load(),
		"buildings_count":     bCount,
		"measurements_count":  mCount,
		"audit_entries_count": len(h.Store.auditLedger.Entries()),
	})
}

func safeRate(num, den int) float64 {
	if den == 0 {
		return 0
	}
	return float64(num) / float64(den)
}

// Simple per-IP token-bucket rate limiter middleware.
type RateLimiter struct {
	mu      sync.Mutex
	buckets map[string]*bucket
	rate    float64
	burst   float64
}

type bucket struct {
	tokens float64
	last   time.Time
}

func NewRateLimiter(rps, burst float64) *RateLimiter {
	return &RateLimiter{buckets: make(map[string]*bucket), rate: rps, burst: burst}
}

func (rl *RateLimiter) Allow(ip string, now time.Time) bool {
	rl.mu.Lock()
	defer rl.mu.Unlock()
	b, ok := rl.buckets[ip]
	if !ok {
		rl.buckets[ip] = &bucket{tokens: rl.burst - 1, last: now}
		return true
	}
	elapsed := now.Sub(b.last).Seconds()
	b.tokens = minF(rl.burst, b.tokens+elapsed*rl.rate)
	b.last = now
	if b.tokens < 1 {
		return false
	}
	b.tokens--
	return true
}

func minF(a, b float64) float64 {
	if a < b {
		return a
	}
	return b
}

func ClientIP(r *http.Request) string {
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		return r.RemoteAddr
	}
	return host
}

// Keep unused imports referenced cleanly
var _ = ledger.New
var _ = reputation.ModelVersion
