package api

import (
	"net/http"

	"hydroledger-prototype/platform/accounting"
	"hydroledger-prototype/platform/allocation"
	"hydroledger-prototype/platform/bank"
	"hydroledger-prototype/platform/credits"
	"hydroledger-prototype/platform/wis"
)

func (h *Handler) registerPhase2Routes(mux *http.ServeMux) {

	mux.HandleFunc("GET /api/v1/buildings/{building_id}/water-independence", h.getBuildingWIS)
	mux.HandleFunc("GET /api/v1/buildings/{building_id}/water-independence/history", h.getBuildingWISHistory)
	mux.HandleFunc("GET /api/v1/water-independence/ward/{ward_id}", h.getWardWIS)
	mux.HandleFunc("GET /api/v1/water-independence/methodology", h.getWISMethodology)
	mux.HandleFunc("POST /api/v1/water-independence/recalculate", h.recalculateWIS)

	mux.HandleFunc("POST /api/v1/allocation/nodes", h.upsertAllocNode)
	mux.HandleFunc("POST /api/v1/allocation/edges", h.createAllocEdge)
	mux.HandleFunc("GET /api/v1/allocation/network/{ward_id}", h.getAllocNetwork)
	mux.HandleFunc("POST /api/v1/allocation/plan", h.createAllocPlan)
	mux.HandleFunc("GET /api/v1/allocation/plans/{id}", h.getAllocPlan)
	mux.HandleFunc("GET /api/v1/allocation/ward/{ward_id}", h.listWardAllocPlans)
	mux.HandleFunc("POST /api/v1/allocation/plans/{id}/approve", h.approveAllocPlan)
	mux.HandleFunc("POST /api/v1/allocation/plans/{id}/reject", h.rejectAllocPlan)

	mux.HandleFunc("GET /api/v1/credits/accounts/{building_id}", h.getCreditAccount)
	mux.HandleFunc("GET /api/v1/credits/transactions", h.listCreditTransactions)
	mux.HandleFunc("POST /api/v1/credits/issue", h.issueCredits)
	mux.HandleFunc("POST /api/v1/credits/transfer", h.transferCredits)
	mux.HandleFunc("POST /api/v1/credits/redeem", h.redeemCredits)
	mux.HandleFunc("POST /api/v1/credits/reverse", h.reverseCredits)
	mux.HandleFunc("GET /api/v1/credits/ledger/verify", h.verifyCreditLedger)
	mux.HandleFunc("GET /api/v1/credits/ward/{ward_id}", h.listWardCreditAccounts)

	mux.HandleFunc("POST /api/v1/bank/participants", h.enrollBankParticipant)
	mux.HandleFunc("GET /api/v1/bank/participants", h.listBankParticipants)
	mux.HandleFunc("POST /api/v1/bank/surplus", h.registerSurplus)
	mux.HandleFunc("GET /api/v1/bank/surplus", h.listSurplus)
	mux.HandleFunc("POST /api/v1/bank/demand", h.registerDemand)
	mux.HandleFunc("GET /api/v1/bank/demand", h.listDemand)
	mux.HandleFunc("POST /api/v1/bank/match", h.matchBankSupplyDemand)
	mux.HandleFunc("POST /api/v1/bank/transfers/{id}/confirm", h.confirmBankTransfer)
	mux.HandleFunc("GET /api/v1/bank/transfers", h.listBankTransfers)
}

func (h *Handler) computeBuildingWISLocked(bldgID, wardID string, gwDeclining bool) (wis.ScoreResult, bool) {
	b, ok := h.Store.buildings[bldgID]
	if !ok {
		return wis.ScoreResult{}, false
	}
	var latestAcc *accounting.WaterAccount
	for i := len(h.Store.accounts) - 1; i >= 0; i-- {
		if h.Store.accounts[i].BuildingID == bldgID {
			a := h.Store.accounts[i]
			latestAcc = &a
			break
		}
	}
	var totCap, totClose float64
	for _, tk := range h.Store.tanks {
		if tk.BuildingID == bldgID {
			totCap += tk.CapacityLitres
			for j := len(h.Store.tankLevels) - 1; j >= 0; j-- {
				if h.Store.tankLevels[j].TankID == tk.ID {
					totClose += h.Store.tankLevels[j].VolumeLitres
					break
				}
			}
		}
	}
	if totCap == 0 {
		totCap = b.CapacityLitres
	}

	in := wis.Input{
		BuildingID:           bldgID,
		OrganisationID:       b.OrganisationID,
		WardID:               wardID,
		TotalTankCapacityL:   totCap,
		ClosingStorageLitres: totClose,
		OccupancyCount:       b.OccupancyCount,
		GroundwaterDeclining: gwDeclining,
		VerifiedFraction:     h.computeVerifiedFractionLocked(bldgID),
	}
	if latestAcc != nil {
		in.MunicipalLitres = latestAcc.MunicipalInflowLitres
		in.BorewellLitres = latestAcc.BorewellInflowLitres
		in.TankerLitres = latestAcc.TankerInflowLitres
		in.VerifiedRainwaterL = latestAcc.RainwaterInflowLitres
		in.ClosingStorageLitres = latestAcc.ClosingStorageLitres
		in.DailyDemandLitres = latestAcc.ConsumptionLitres
		in.DataCompleteness = latestAcc.DataCompleteness
		in.IsSimulated = latestAcc.IsSimulated
	} else {
		in.DataCompleteness = 0.0
	}
	res := wis.Calculate(in, h.Store.wisWeights, h.now())
	res.ID = newUUID()
	h.Store.wisScores[bldgID] = append(h.Store.wisScores[bldgID], res)
	if h.Store.DB != nil {
		_, _ = h.Store.DB.Exec(
			`INSERT INTO water_independence_scores (id, building_id, organisation_id, ward_id, model_version, overall_score, status, confidence_level, data_completeness, storage_resilience_days, groundwater_dependency_ratio, is_simulated, computed_at)
			 VALUES ($1,$2,NULLIF($3,'')::uuid,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13) ON CONFLICT (id) DO NOTHING`,
			res.ID, res.BuildingID, res.OrganisationID, res.WardID, res.ModelVersion, res.OverallScore, res.Status, res.ConfidenceLevel, res.DataCompleteness, res.StorageResilienceDays, res.GroundwaterDependencyRatio, res.IsSimulated, res.ComputedAt)
		for _, c := range res.Components {
			_, _ = h.Store.DB.Exec(
				`INSERT INTO water_independence_components (id, score_id, component_key, raw_value, normalized_score, weight, weighted_contribution, notes)
				 VALUES ($1,$2,$3,$4,$5,$6,$7,$8) ON CONFLICT (id) DO NOTHING`,
				newUUID(), res.ID, c.Key, c.RawValue, c.NormalizedScore, c.Weight, c.WeightedContribution, c.Notes)
		}
	}
	return res, true
}

func (h *Handler) computeVerifiedFractionLocked(bldgID string) float64 {
	var total, accepted int
	for _, m := range h.Store.measurements {
		if m.BuildingID != bldgID {
			continue
		}
		total++
		if m.VerificationState == "ACCEPT" {
			accepted++
		}
	}
	if total == 0 {
		return 0.0
	}
	return float64(accepted) / float64(total)
}

func (h *Handler) getBuildingWIS(w http.ResponseWriter, r *http.Request) {
	p, err := h.principal(r)
	if err != nil {
		writeErr(w, http.StatusUnauthorized, err.Error())
		return
	}
	bldgID := r.PathValue("building_id")
	h.Store.mu.Lock()
	defer h.Store.mu.Unlock()
	b, ok := h.Store.buildings[bldgID]
	if !ok {
		writeErr(w, http.StatusNotFound, "building not found")
		return
	}
	if err := p.CheckOrgAccess(b.OrganisationID); err != nil {
		writeErr(w, http.StatusForbidden, "forbidden")
		return
	}
	hist := h.Store.wisScores[bldgID]
	if len(hist) > 0 {
		writeJSON(w, http.StatusOK, hist[len(hist)-1])
		return
	}
	res, _ := h.computeBuildingWISLocked(bldgID, r.URL.Query().Get("ward_id"), false)
	writeJSON(w, http.StatusOK, res)
}

func (h *Handler) getBuildingWISHistory(w http.ResponseWriter, r *http.Request) {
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
	hist := h.Store.wisScores[bldgID]
	writeJSON(w, http.StatusOK, map[string]any{"items": hist, "count": len(hist)})
}

func (h *Handler) getWardWIS(w http.ResponseWriter, r *http.Request) {
	if _, err := h.principal(r); err != nil {
		writeErr(w, http.StatusUnauthorized, err.Error())
		return
	}
	wardID := r.PathValue("ward_id")
	h.Store.mu.RLock()
	defer h.Store.mu.RUnlock()
	var latest []wis.ScoreResult
	for _, hist := range h.Store.wisScores {
		if len(hist) > 0 {
			s := hist[len(hist)-1]
			if wardID == "all" || s.WardID == "" || s.WardID == wardID {
				latest = append(latest, s)
			}
		}
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"summary": wis.AggregateWard(wardID, latest),
		"items":   latest,
	})
}

func (h *Handler) getWISMethodology(w http.ResponseWriter, r *http.Request) {
	if _, err := h.principal(r); err != nil {
		writeErr(w, http.StatusUnauthorized, err.Error())
		return
	}
	h.Store.mu.RLock()
	wCfg := h.Store.wisWeights
	h.Store.mu.RUnlock()
	writeJSON(w, http.StatusOK, map[string]any{
		"weights":          wCfg,
		"scale":            "0-100",
		"gating_rule":      "Returns INSUFFICIENT_DATA when data_completeness < 0.4 or no inflow/storage evidence exists.",
		"groundwater_note": "Groundwater extraction dependency never improves WIS; declining aquifer trends apply a sustainability penalty.",
	})
}

func (h *Handler) recalculateWIS(w http.ResponseWriter, r *http.Request) {
	p, err := h.principal(r)
	if err != nil {
		writeErr(w, http.StatusUnauthorized, err.Error())
		return
	}
	if !p.CanWriteBuilding() {
		writeErr(w, http.StatusForbidden, "forbidden")
		return
	}
	var req struct {
		BuildingID           string       `json:"building_id"`
		WardID               string       `json:"ward_id"`
		GroundwaterDeclining bool         `json:"groundwater_declining"`
		Weights              *wis.Weights `json:"weights,omitempty"`
	}
	_ = decodeJSON(r, &req)
	h.Store.mu.Lock()
	defer h.Store.mu.Unlock()
	if req.Weights != nil && req.Weights.ModelVersion != "" {
		h.Store.wisWeights = *req.Weights
	}
	if req.BuildingID != "" {
		res, ok := h.computeBuildingWISLocked(req.BuildingID, req.WardID, req.GroundwaterDeclining)
		if !ok {
			writeErr(w, http.StatusNotFound, "building not found")
			return
		}
		writeJSON(w, http.StatusOK, res)
		return
	}
	var out []wis.ScoreResult
	for id := range h.Store.buildings {
		if res, ok := h.computeBuildingWISLocked(id, req.WardID, req.GroundwaterDeclining); ok {
			out = append(out, res)
		}
	}
	writeJSON(w, http.StatusOK, map[string]any{"items": out, "count": len(out)})
}

func (h *Handler) upsertAllocNode(w http.ResponseWriter, r *http.Request) {
	p, err := h.principal(r)
	if err != nil {
		writeErr(w, http.StatusUnauthorized, err.Error())
		return
	}
	if !p.CanWriteBuilding() {
		writeErr(w, http.StatusForbidden, "forbidden")
		return
	}
	var n allocation.Node
	if err := decodeJSON(r, &n); err != nil || n.Name == "" || n.NodeType == "" {
		writeErr(w, http.StatusBadRequest, "name and node_type are required")
		return
	}
	if n.ID == "" {
		n.ID = newUUID()
	}
	h.Store.mu.Lock()
	h.Store.allocNodes[n.ID] = n
	h.Store.mu.Unlock()
	writeJSON(w, http.StatusCreated, n)
}

func (h *Handler) createAllocEdge(w http.ResponseWriter, r *http.Request) {
	p, err := h.principal(r)
	if err != nil {
		writeErr(w, http.StatusUnauthorized, err.Error())
		return
	}
	if !p.CanWriteBuilding() {
		writeErr(w, http.StatusForbidden, "forbidden")
		return
	}
	var e allocation.Edge
	if err := decodeJSON(r, &e); err != nil || e.FromNodeID == "" || e.ToNodeID == "" {
		writeErr(w, http.StatusBadRequest, "from_node_id and to_node_id are required")
		return
	}
	if e.ID == "" {
		e.ID = newUUID()
	}
	e.Active = true
	h.Store.mu.Lock()
	h.Store.allocEdges = append(h.Store.allocEdges, e)
	h.Store.mu.Unlock()
	writeJSON(w, http.StatusCreated, e)
}

func (h *Handler) getAllocNetwork(w http.ResponseWriter, r *http.Request) {
	if _, err := h.principal(r); err != nil {
		writeErr(w, http.StatusUnauthorized, err.Error())
		return
	}
	wardID := r.PathValue("ward_id")
	h.Store.mu.RLock()
	defer h.Store.mu.RUnlock()
	var nodes []allocation.Node
	for _, n := range h.Store.allocNodes {
		if wardID == "all" || n.WardID == wardID {
			nodes = append(nodes, n)
		}
	}
	writeJSON(w, http.StatusOK, map[string]any{"ward_id": wardID, "nodes": nodes, "edges": h.Store.allocEdges})
}

func (h *Handler) createAllocPlan(w http.ResponseWriter, r *http.Request) {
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
		WardID        string                  `json:"ward_id"`
		TransferMode  allocation.TransferMode `json:"transfer_mode"`
		MaxTankerCapL float64                 `json:"max_tanker_capacity_l"`
		IsSimulated   bool                    `json:"is_simulated"`
	}
	_ = decodeJSON(r, &req)
	if req.TransferMode == "" {
		req.TransferMode = allocation.ModeTanker
	}
	h.Store.mu.Lock()
	defer h.Store.mu.Unlock()
	var nodes []allocation.Node
	for _, n := range h.Store.allocNodes {
		if req.WardID == "" || req.WardID == "all" || n.WardID == req.WardID {
			nodes = append(nodes, n)
		}
	}
	var plan allocation.Plan
	if req.TransferMode == allocation.ModeHydraulicOverflow {
		plan = allocation.PlanHydraulicOverflow(newUUID(), req.WardID, nodes, h.Store.allocEdges, req.IsSimulated, h.now())
	} else {
		plan = allocation.PlanTankerAllocation(newUUID(), req.WardID, nodes, h.Store.allocEdges, req.MaxTankerCapL, req.IsSimulated, h.now())
	}
	h.Store.allocPlans[plan.ID] = plan
	writeJSON(w, http.StatusCreated, plan)
}

func (h *Handler) getAllocPlan(w http.ResponseWriter, r *http.Request) {
	if _, err := h.principal(r); err != nil {
		writeErr(w, http.StatusUnauthorized, err.Error())
		return
	}
	h.Store.mu.RLock()
	plan, ok := h.Store.allocPlans[r.PathValue("id")]
	h.Store.mu.RUnlock()
	if !ok {
		writeErr(w, http.StatusNotFound, "allocation plan not found")
		return
	}
	writeJSON(w, http.StatusOK, plan)
}

func (h *Handler) listWardAllocPlans(w http.ResponseWriter, r *http.Request) {
	if _, err := h.principal(r); err != nil {
		writeErr(w, http.StatusUnauthorized, err.Error())
		return
	}
	wardID := r.PathValue("ward_id")
	h.Store.mu.RLock()
	defer h.Store.mu.RUnlock()
	var out []allocation.Plan
	for _, pl := range h.Store.allocPlans {
		if wardID == "all" || pl.WardID == wardID {
			out = append(out, pl)
		}
	}
	writeJSON(w, http.StatusOK, map[string]any{"items": out, "count": len(out)})
}

func (h *Handler) approveAllocPlan(w http.ResponseWriter, r *http.Request) {
	h.decideAllocPlan(w, r, true)
}

func (h *Handler) rejectAllocPlan(w http.ResponseWriter, r *http.Request) {
	h.decideAllocPlan(w, r, false)
}

func (h *Handler) decideAllocPlan(w http.ResponseWriter, r *http.Request, approve bool) {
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
		Reason string `json:"reason"`
	}
	_ = decodeJSON(r, &req)
	id := r.PathValue("id")
	h.Store.mu.Lock()
	defer h.Store.mu.Unlock()
	pl, ok := h.Store.allocPlans[id]
	if !ok {
		writeErr(w, http.StatusNotFound, "allocation plan not found")
		return
	}
	if err := pl.Decide(approve, p.UserID, req.Reason, h.now()); err != nil {
		writeErr(w, http.StatusConflict, err.Error())
		return
	}
	h.Store.allocPlans[id] = pl
	writeJSON(w, http.StatusOK, pl)
}

func (h *Handler) getCreditAccount(w http.ResponseWriter, r *http.Request) {
	p, err := h.principal(r)
	if err != nil {
		writeErr(w, http.StatusUnauthorized, err.Error())
		return
	}
	bldgID := r.PathValue("building_id")
	h.Store.mu.RLock()
	b, exists := h.Store.buildings[bldgID]
	h.Store.mu.RUnlock()
	if exists {
		if err := p.CheckOrgAccess(b.OrganisationID); err != nil {
			writeErr(w, http.StatusForbidden, "forbidden")
			return
		}
	}
	acc, _ := h.Store.creditLedger.GetAccount(bldgID)
	writeJSON(w, http.StatusOK, map[string]any{"account": acc, "disclaimer": credits.LegalDisclaimer})
}

func (h *Handler) listCreditTransactions(w http.ResponseWriter, r *http.Request) {
	if _, err := h.principal(r); err != nil {
		writeErr(w, http.StatusUnauthorized, err.Error())
		return
	}
	txs := h.Store.creditLedger.ListTransactions()
	writeJSON(w, http.StatusOK, map[string]any{"items": txs, "count": len(txs), "disclaimer": credits.LegalDisclaimer})
}

func (h *Handler) issueCredits(w http.ResponseWriter, r *http.Request) {
	p, err := h.principal(r)
	if err != nil {
		writeErr(w, http.StatusUnauthorized, err.Error())
		return
	}
	if !p.CanOperateDevices() {
		writeErr(w, http.StatusForbidden, "forbidden")
		return
	}
	var req credits.IssueRequest
	if err := decodeJSON(r, &req); err != nil {
		writeErr(w, http.StatusBadRequest, "invalid JSON")
		return
	}
	if req.Actor == "" {
		req.Actor = p.UserID
	}
	tx, err := h.Store.creditLedger.Issue(newUUID(), req, h.now())
	if err != nil {
		writeErr(w, http.StatusUnprocessableEntity, err.Error())
		return
	}
	writeJSON(w, http.StatusCreated, tx)
}

func (h *Handler) transferCredits(w http.ResponseWriter, r *http.Request) {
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
		FromBuildingID string  `json:"from_building_id"`
		ToBuildingID   string  `json:"to_building_id"`
		Quantity       float64 `json:"quantity"`
		EvidenceRef    string  `json:"evidence_ref"`
		AuthRef        string  `json:"authorization_ref"`
		IsSimulated    bool    `json:"is_simulated"`
	}
	if err := decodeJSON(r, &req); err != nil {
		writeErr(w, http.StatusBadRequest, "invalid JSON")
		return
	}
	tx, err := h.Store.creditLedger.Transfer(newUUID(), req.FromBuildingID, req.ToBuildingID, req.Quantity, req.EvidenceRef, p.UserID, req.AuthRef, req.IsSimulated, h.now())
	if err != nil {
		writeErr(w, http.StatusUnprocessableEntity, err.Error())
		return
	}
	writeJSON(w, http.StatusCreated, tx)
}

func (h *Handler) redeemCredits(w http.ResponseWriter, r *http.Request) {
	p, err := h.principal(r)
	if err != nil {
		writeErr(w, http.StatusUnauthorized, err.Error())
		return
	}
	if !p.CanWriteBuilding() {
		writeErr(w, http.StatusForbidden, "forbidden")
		return
	}
	var req struct {
		BuildingID  string  `json:"building_id"`
		Quantity    float64 `json:"quantity"`
		EvidenceRef string  `json:"evidence_ref"`
		AuthRef     string  `json:"authorization_ref"`
		IsSimulated bool    `json:"is_simulated"`
	}
	if err := decodeJSON(r, &req); err != nil {
		writeErr(w, http.StatusBadRequest, "invalid JSON")
		return
	}
	tx, err := h.Store.creditLedger.Redeem(newUUID(), req.BuildingID, req.Quantity, req.EvidenceRef, p.UserID, req.AuthRef, req.IsSimulated, h.now())
	if err != nil {
		writeErr(w, http.StatusUnprocessableEntity, err.Error())
		return
	}
	writeJSON(w, http.StatusCreated, tx)
}

func (h *Handler) reverseCredits(w http.ResponseWriter, r *http.Request) {
	p, err := h.principal(r)
	if err != nil {
		writeErr(w, http.StatusUnauthorized, err.Error())
		return
	}
	if !p.CanReadAudit() {
		writeErr(w, http.StatusForbidden, "forbidden")
		return
	}
	var req struct {
		TargetTxID string `json:"target_tx_id"`
		Reason     string `json:"reason"`
	}
	if err := decodeJSON(r, &req); err != nil {
		writeErr(w, http.StatusBadRequest, "invalid JSON")
		return
	}
	tx, err := h.Store.creditLedger.Reverse(newUUID(), req.TargetTxID, p.UserID, req.Reason, h.now())
	if err != nil {
		writeErr(w, http.StatusUnprocessableEntity, err.Error())
		return
	}
	writeJSON(w, http.StatusCreated, tx)
}

func (h *Handler) verifyCreditLedger(w http.ResponseWriter, r *http.Request) {
	if _, err := h.principal(r); err != nil {
		writeErr(w, http.StatusUnauthorized, err.Error())
		return
	}
	err := h.Store.creditLedger.Verify()
	writeJSON(w, http.StatusOK, map[string]any{
		"valid":      err == nil,
		"error":      errString(err),
		"tx_count":   len(h.Store.creditLedger.ListTransactions()),
		"disclaimer": credits.LegalDisclaimer,
	})
}

func (h *Handler) listWardCreditAccounts(w http.ResponseWriter, r *http.Request) {
	if _, err := h.principal(r); err != nil {
		writeErr(w, http.StatusUnauthorized, err.Error())
		return
	}
	wardID := r.PathValue("ward_id")
	if wardID == "all" {
		wardID = ""
	}
	accs := h.Store.creditLedger.ListAccountsByWard(wardID)
	writeJSON(w, http.StatusOK, map[string]any{"items": accs, "count": len(accs), "disclaimer": credits.LegalDisclaimer})
}

func (h *Handler) enrollBankParticipant(w http.ResponseWriter, r *http.Request) {
	p, err := h.principal(r)
	if err != nil {
		writeErr(w, http.StatusUnauthorized, err.Error())
		return
	}
	if !p.CanWriteBuilding() {
		writeErr(w, http.StatusForbidden, "forbidden")
		return
	}
	var part bank.Participant
	if err := decodeJSON(r, &part); err != nil || part.BuildingID == "" {
		writeErr(w, http.StatusBadRequest, "building_id is required")
		return
	}
	part.ID = newUUID()
	if part.Status == "" {
		part.Status = "ACTIVE"
	}
	part.EnrolledAt = h.now()
	h.Store.mu.Lock()
	h.Store.bankParts[part.BuildingID] = part
	h.Store.mu.Unlock()
	writeJSON(w, http.StatusCreated, part)
}

func (h *Handler) listBankParticipants(w http.ResponseWriter, r *http.Request) {
	if _, err := h.principal(r); err != nil {
		writeErr(w, http.StatusUnauthorized, err.Error())
		return
	}
	h.Store.mu.RLock()
	defer h.Store.mu.RUnlock()
	var out []bank.Participant
	for _, bp := range h.Store.bankParts {
		out = append(out, bp)
	}
	writeJSON(w, http.StatusOK, map[string]any{"items": out, "count": len(out)})
}

func (h *Handler) registerSurplus(w http.ResponseWriter, r *http.Request) {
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
		BuildingID         string  `json:"building_id"`
		WardID             string  `json:"ward_id"`
		ClosingStorageL    float64 `json:"closing_storage_litres"`
		ExpectedDemand24hL float64 `json:"expected_demand_24h_litres"`
		VerifiedFraction   float64 `json:"verified_fraction"`
		WaterQualityStatus string  `json:"water_quality_status"`
		EvidenceRef        string  `json:"evidence_ref"`
	}
	if err := decodeJSON(r, &req); err != nil || req.BuildingID == "" {
		writeErr(w, http.StatusBadRequest, "building_id is required")
		return
	}
	h.Store.mu.Lock()
	defer h.Store.mu.Unlock()
	bp, ok := h.Store.bankParts[req.BuildingID]
	if !ok {
		writeErr(w, http.StatusNotFound, "building is not enrolled as a Rainwater Bank participant")
		return
	}
	if req.VerifiedFraction == 0 {
		req.VerifiedFraction = 1.0
	}
	eligible := bank.DiscoverEligibleSurplus(bp, req.ClosingStorageL, req.ExpectedDemand24hL, req.VerifiedFraction)
	if eligible <= 0 {
		writeErr(w, http.StatusUnprocessableEntity, "no eligible transferable surplus after reserving essential storage, demand, and safety margin")
		return
	}
	if req.WaterQualityStatus == "" {
		req.WaterQualityStatus = "NON_POTABLE_RWH"
	}
	offer := bank.SurplusOffer{
		ID:                    newUUID(),
		BuildingID:            req.BuildingID,
		WardID:                req.WardID,
		EligibleSurplusLitres: eligible,
		WaterQualityStatus:    req.WaterQualityStatus,
		EvidenceRef:           req.EvidenceRef,
		Status:                "OPEN",
		CreatedAt:             h.now(),
	}
	h.Store.surplusOffers = append(h.Store.surplusOffers, offer)
	writeJSON(w, http.StatusCreated, offer)
}

func (h *Handler) listSurplus(w http.ResponseWriter, r *http.Request) {
	if _, err := h.principal(r); err != nil {
		writeErr(w, http.StatusUnauthorized, err.Error())
		return
	}
	h.Store.mu.RLock()
	defer h.Store.mu.RUnlock()
	writeJSON(w, http.StatusOK, map[string]any{"items": h.Store.surplusOffers, "count": len(h.Store.surplusOffers)})
}

func (h *Handler) registerDemand(w http.ResponseWriter, r *http.Request) {
	p, err := h.principal(r)
	if err != nil {
		writeErr(w, http.StatusUnauthorized, err.Error())
		return
	}
	if !p.CanOperateDevices() {
		writeErr(w, http.StatusForbidden, "forbidden")
		return
	}
	var req bank.DemandRequest
	if err := decodeJSON(r, &req); err != nil || req.BuildingID == "" || req.RequestedLitres <= 0 {
		writeErr(w, http.StatusBadRequest, "building_id and positive requested_litres are required")
		return
	}
	req.ID = newUUID()
	if req.RequiredQuality == "" {
		req.RequiredQuality = "NON_POTABLE_RWH"
	}
	if req.Priority <= 0 {
		req.Priority = 1
	}
	req.Status = "OPEN"
	req.CreatedAt = h.now()
	h.Store.mu.Lock()
	h.Store.demandReqs = append(h.Store.demandReqs, req)
	h.Store.mu.Unlock()
	writeJSON(w, http.StatusCreated, req)
}

func (h *Handler) listDemand(w http.ResponseWriter, r *http.Request) {
	if _, err := h.principal(r); err != nil {
		writeErr(w, http.StatusUnauthorized, err.Error())
		return
	}
	h.Store.mu.RLock()
	defer h.Store.mu.RUnlock()
	writeJSON(w, http.StatusOK, map[string]any{"items": h.Store.demandReqs, "count": len(h.Store.demandReqs)})
}

func (h *Handler) matchBankSupplyDemand(w http.ResponseWriter, r *http.Request) {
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
		WardID string `json:"ward_id"`
	}
	_ = decodeJSON(r, &req)
	h.Store.mu.Lock()
	defer h.Store.mu.Unlock()

	var nodes []allocation.Node
	var supIDs, demIDs []string
	for _, s := range h.Store.surplusOffers {
		if s.Status == "OPEN" && (req.WardID == "" || s.WardID == req.WardID) {
			nodes = append(nodes, allocation.Node{
				ID:                 s.BuildingID,
				BuildingID:         s.BuildingID,
				WardID:             s.WardID,
				NodeType:           "rwh_structure",
				Name:               s.BuildingID,
				CapacityLitres:     s.EligibleSurplusLitres,
				AvailableLitres:    s.EligibleSurplusLitres,
				WaterQualityStatus: s.WaterQualityStatus,
				TransferPermitted:  true,
			})
			supIDs = append(supIDs, s.BuildingID)
		}
	}
	for _, d := range h.Store.demandReqs {
		if d.Status == "OPEN" && (req.WardID == "" || d.WardID == req.WardID) {
			nodes = append(nodes, allocation.Node{
				ID:                d.BuildingID,
				BuildingID:        d.BuildingID,
				WardID:            d.WardID,
				NodeType:          "residential",
				Name:              d.BuildingID,
				CapacityLitres:    d.RequestedLitres * 2,
				DemandLitres:      d.RequestedLitres,
				RequiredQuality:   d.RequiredQuality,
				TransferPermitted: true,
				Priority:          d.Priority,
			})
			demIDs = append(demIDs, d.BuildingID)
		}
	}
	var edges []allocation.Edge
	for _, s := range supIDs {
		for _, d := range demIDs {
			if s != d {
				edges = append(edges, allocation.Edge{
					ID:              s + "->" + d,
					FromNodeID:      s,
					ToNodeID:        d,
					TransferMode:    allocation.ModeTanker,
					DistanceKM:      1.2,
					TravelTimeMin:   8,
					CostPerKL:       85,
					TankerCapacityL: 10000,
					Active:          true,
				})
			}
		}
	}
	plan := allocation.PlanTankerAllocation(newUUID(), req.WardID, nodes, edges, 10000, true, h.now())
	h.Store.allocPlans[plan.ID] = plan
	writeJSON(w, http.StatusCreated, plan)
}

func (h *Handler) confirmBankTransfer(w http.ResponseWriter, r *http.Request) {
	p, err := h.principal(r)
	if err != nil {
		writeErr(w, http.StatusUnauthorized, err.Error())
		return
	}
	if !p.CanOperateDevices() {
		writeErr(w, http.StatusForbidden, "forbidden")
		return
	}
	planID := r.PathValue("id")
	var req struct {
		FromBuildingID  string  `json:"from_building_id"`
		ToBuildingID    string  `json:"to_building_id"`
		DeliveredLitres float64 `json:"delivered_litres"`
		EvidenceRef     string  `json:"evidence_ref"`
	}
	if err := decodeJSON(r, &req); err != nil || req.FromBuildingID == "" || req.ToBuildingID == "" || req.DeliveredLitres <= 0 {
		writeErr(w, http.StatusBadRequest, "from_building_id, to_building_id, and positive delivered_litres are required")
		return
	}
	if req.EvidenceRef == "" {
		req.EvidenceRef = "transfer:" + planID + ":" + req.FromBuildingID + ":" + req.ToBuildingID
	}
	now := h.now()
	tx, err := h.Store.creditLedger.Issue(newUUID(), credits.IssueRequest{
		BuildingID:          req.FromBuildingID,
		QuantityKL:          req.DeliveredLitres / 1000.0,
		EvidenceRef:         req.EvidenceRef,
		VerificationState:   "ACCEPT",
		MeasurementBoundary: "building_inlet",
		WaterQualityOK:      true,
		Actor:               p.UserID,
		AuthorizationRef:    planID,
		IsSimulated:         true,
	}, now)
	if err != nil {
		writeErr(w, http.StatusUnprocessableEntity, err.Error())
		return
	}
	conf := bank.TransferConfirmation{
		ID:              newUUID(),
		PlanID:          planID,
		FromBuildingID:  req.FromBuildingID,
		ToBuildingID:    req.ToBuildingID,
		DeliveredLitres: req.DeliveredLitres,
		EvidenceRef:     req.EvidenceRef,
		CreditTxID:      tx.ID,
		ConfirmedBy:     p.UserID,
		ConfirmedAt:     now,
	}
	h.Store.mu.Lock()
	h.Store.transfers = append(h.Store.transfers, conf)
	h.Store.mu.Unlock()
	writeJSON(w, http.StatusCreated, map[string]any{"confirmation": conf, "credit_transaction": tx})
}

func (h *Handler) listBankTransfers(w http.ResponseWriter, r *http.Request) {
	if _, err := h.principal(r); err != nil {
		writeErr(w, http.StatusUnauthorized, err.Error())
		return
	}
	h.Store.mu.RLock()
	defer h.Store.mu.RUnlock()
	writeJSON(w, http.StatusOK, map[string]any{"items": h.Store.transfers, "count": len(h.Store.transfers)})
}

func errString(err error) string {
	if err == nil {
		return ""
	}
	return err.Error()
}
