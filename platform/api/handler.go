package api

import (
	"crypto/ed25519"
	"encoding/base64"
	"encoding/json"
	"errors"
	"net/http"
	"strconv"
	"strings"
	"time"

	"hydroledger-prototype/platform/accounting"
	"hydroledger-prototype/platform/auth"
	"hydroledger-prototype/platform/buildings"
	"hydroledger-prototype/platform/sensors"
	"hydroledger-prototype/platform/sources"
	"hydroledger-prototype/platform/tanks"
	"hydroledger-prototype/platform/verification"
)

type Handler struct {
	Store       *Store
	RequireAuth bool
	Now         func() time.Time
}

func NewHandler(store *Store, requireAuth bool, now func() time.Time) *Handler {
	if now == nil {
		now = time.Now
	}
	return &Handler{Store: store, RequireAuth: requireAuth, Now: now}
}

func (h *Handler) now() time.Time { return h.Now().UTC() }

func (h *Handler) RegisterRoutes(mux *http.ServeMux) {

	mux.HandleFunc("POST /api/v1/organisations", h.createOrganisation)
	mux.HandleFunc("GET /api/v1/organisations", h.listOrganisations)
	mux.HandleFunc("POST /api/v1/organisations/{org_id}/memberships", h.createMembership)

	mux.HandleFunc("POST /api/v1/buildings", h.createBuilding)
	mux.HandleFunc("GET /api/v1/buildings", h.listBuildings)
	mux.HandleFunc("GET /api/v1/buildings/{building_id}", h.getBuilding)
	mux.HandleFunc("PATCH /api/v1/buildings/{building_id}", h.updateBuilding)
	mux.HandleFunc("POST /api/v1/buildings/{building_id}/archive", h.archiveBuilding)

	mux.HandleFunc("POST /api/v1/buildings/{building_id}/sources", h.createSource)
	mux.HandleFunc("GET /api/v1/buildings/{building_id}/sources", h.listBuildingSources)
	mux.HandleFunc("GET /api/v1/water-sources", h.listAllSources)
	mux.HandleFunc("POST /api/v1/buildings/{building_id}/meters", h.createMeter)
	mux.HandleFunc("GET /api/v1/buildings/{building_id}/meters", h.listBuildingMeters)
	mux.HandleFunc("POST /api/v1/water-sources/{source_id}/measurements", h.recordSourceMeasurement)
	mux.HandleFunc("POST /api/v1/buildings/{building_id}/tanker-deliveries", h.recordTankerDelivery)
	mux.HandleFunc("GET /api/v1/buildings/{building_id}/tanker-deliveries", h.listTankerDeliveries)

	mux.HandleFunc("POST /api/v1/buildings/{building_id}/tanks", h.createTank)
	mux.HandleFunc("GET /api/v1/buildings/{building_id}/tanks", h.listBuildingTanks)
	mux.HandleFunc("POST /api/v1/tanks/{tank_id}/levels", h.recordTankLevel)
	mux.HandleFunc("GET /api/v1/tanks/{tank_id}/levels", h.listTankLevels)

	mux.HandleFunc("POST /api/v1/buildings/{building_id}/consumption", h.recordConsumption)
	mux.HandleFunc("POST /api/v1/buildings/{building_id}/reconciliation", h.reconcileBuilding)
	mux.HandleFunc("GET /api/v1/buildings/{building_id}/water-account", h.getWaterAccounts)

	mux.HandleFunc("GET /api/v1/verification", h.listVerificationEvidence)
	mux.HandleFunc("POST /api/v1/devices", h.enrollDevice)
	mux.HandleFunc("GET /api/v1/devices", h.listDevices)
	mux.HandleFunc("POST /api/v1/devices/{device_id}/revoke", h.revokeDevice)
	mux.HandleFunc("GET /api/v1/devices/{device_id}/health", h.getDeviceHealth)
	mux.HandleFunc("POST /api/v1/devices/{device_id}/health", h.updateDeviceHealth)
	mux.HandleFunc("POST /api/v1/maintenance", h.createMaintenance)
	mux.HandleFunc("GET /api/v1/maintenance", h.listMaintenance)

	mux.HandleFunc("GET /api/v1/scenarios", h.listScenarios)
	mux.HandleFunc("POST /api/v1/simulation/start", h.simStart)
	mux.HandleFunc("POST /api/v1/simulation/pause", h.simPause)
	mux.HandleFunc("POST /api/v1/simulation/resume", h.simResume)
	mux.HandleFunc("POST /api/v1/simulation/stop", h.simStop)
	mux.HandleFunc("POST /api/v1/simulation/step", h.simStep)
	mux.HandleFunc("GET /api/v1/simulation/runs", h.simRuns)
	mux.HandleFunc("GET /api/v1/simulation/events", h.simEvents)
	mux.HandleFunc("POST /api/v1/simulation/evaluations", h.simEvaluate)
	mux.HandleFunc("GET /api/v1/simulation/evaluations", h.simListEvaluations)
	mux.HandleFunc("GET /api/v1/simulation/ground-truth", h.simGroundTruth)

	mux.HandleFunc("GET /api/v1/city/overview", h.cityOverview)
	mux.HandleFunc("GET /api/v1/city/water-intelligence", h.cityWaterIntelligence)
	mux.HandleFunc("GET /api/v1/city/h3/{resolution}", h.cityH3Aggregation)
	mux.HandleFunc("GET /api/v1/reports/building/{building_id}", h.buildingReport)

	h.registerPhase2Routes(mux)

	h.registerHardeningRoutes(mux)

	mux.HandleFunc("POST /api/v1/demo/seed", h.seedDemo100)
	h.registerMetricsMLRoutes(mux)
	h.registerV2Routes(mux)
}

func (h *Handler) principal(r *http.Request) (auth.Principal, error) {
	if p, ok := auth.PrincipalFromContext(r.Context()); ok {
		return p, nil
	}
	rawKey := auth.ExtractAPIKey(r)
	if rawKey != "" {
		hash := auth.HashAPIKey(rawKey)
		h.Store.mu.RLock()
		m, ok := h.Store.apiKeys[hash]
		h.Store.mu.RUnlock()
		if ok && m.Active {
			return auth.Principal{UserID: m.UserID, OrganisationID: m.OrganisationID, Role: m.Role}, nil
		}
		return auth.Principal{}, auth.ErrUnauthenticated
	}
	if !h.RequireAuth {

		org := strings.TrimSpace(r.Header.Get("X-Org-ID"))
		role := auth.Role(strings.TrimSpace(r.Header.Get("X-Role")))
		if role != "" && auth.IsValidRole(role) {
			return auth.Principal{UserID: "dev-user", OrganisationID: org, Role: role}, nil
		}
		return auth.Principal{UserID: "local-admin", OrganisationID: org, Role: auth.RolePlatformAdmin}, nil
	}
	return auth.Principal{}, auth.ErrUnauthenticated
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

func writeErr(w http.ResponseWriter, status int, msg string) {
	writeJSON(w, status, map[string]string{"error": msg})
}

func decodeJSON(r *http.Request, dst any) error {
	if r.Body == nil {
		return errors.New("empty body")
	}
	dec := json.NewDecoder(http.MaxBytesReader(nil, r.Body, 1<<20))
	return dec.Decode(dst)
}

func (h *Handler) createOrganisation(w http.ResponseWriter, r *http.Request) {
	p, err := h.principal(r)
	if err != nil {
		writeErr(w, http.StatusUnauthorized, err.Error())
		return
	}
	if !p.CanManageOrg() {
		writeErr(w, http.StatusForbidden, "insufficient permissions")
		return
	}
	var req struct {
		Name string `json:"name"`
		Slug string `json:"slug"`
	}
	if err := decodeJSON(r, &req); err != nil || strings.TrimSpace(req.Name) == "" {
		writeErr(w, http.StatusBadRequest, "name is required")
		return
	}
	if req.Slug == "" {
		req.Slug = strings.ToLower(strings.ReplaceAll(strings.TrimSpace(req.Name), " ", "-"))
	}
	now := h.now()
	org := auth.Organisation{ID: newUUID(), Name: req.Name, Slug: req.Slug, CreatedAt: now, UpdatedAt: now}
	h.Store.mu.Lock()
	h.Store.orgs[org.ID] = org
	h.Store.mu.Unlock()
	if h.Store.DB != nil {
		_, _ = h.Store.DB.ExecContext(r.Context(),
			`INSERT INTO organisations (id, name, slug, created_at, updated_at) VALUES ($1,$2,$3,$4,$5) ON CONFLICT (slug) DO NOTHING`,
			org.ID, org.Name, org.Slug, org.CreatedAt, org.UpdatedAt)
	}
	writeJSON(w, http.StatusCreated, org)
}

func (h *Handler) listOrganisations(w http.ResponseWriter, r *http.Request) {
	p, err := h.principal(r)
	if err != nil {
		writeErr(w, http.StatusUnauthorized, err.Error())
		return
	}
	h.Store.mu.RLock()
	defer h.Store.mu.RUnlock()
	out := make([]auth.Organisation, 0)
	for _, o := range h.Store.orgs {
		if p.Role == auth.RolePlatformAdmin || p.Role == auth.RoleReadOnlyAuthority || o.ID == p.OrganisationID {
			out = append(out, o)
		}
	}
	writeJSON(w, http.StatusOK, map[string]any{"items": out, "count": len(out)})
}

func (h *Handler) createMembership(w http.ResponseWriter, r *http.Request) {
	p, err := h.principal(r)
	if err != nil {
		writeErr(w, http.StatusUnauthorized, err.Error())
		return
	}
	orgID := r.PathValue("org_id")
	if err := p.CheckOrgAccess(orgID); err != nil || !p.CanManageOrg() {
		writeErr(w, http.StatusForbidden, "forbidden")
		return
	}
	var req struct {
		UserID string    `json:"user_id"`
		Email  string    `json:"email"`
		Role   auth.Role `json:"role"`
		APIKey string    `json:"api_key"`
	}
	if err := decodeJSON(r, &req); err != nil || req.UserID == "" || !auth.IsValidRole(req.Role) {
		writeErr(w, http.StatusBadRequest, "valid user_id and role are required")
		return
	}
	m := auth.Membership{
		ID:             newUUID(),
		OrganisationID: orgID,
		UserID:         req.UserID,
		Email:          req.Email,
		Role:           req.Role,
		Active:         true,
		CreatedAt:      h.now(),
	}
	if req.APIKey != "" {
		m.APIKeyHash = auth.HashAPIKey(req.APIKey)
	}
	h.Store.mu.Lock()
	h.Store.memberships[m.ID] = m
	if m.APIKeyHash != "" {
		h.Store.apiKeys[m.APIKeyHash] = m
	}
	h.Store.mu.Unlock()
	writeJSON(w, http.StatusCreated, m)
}

func (h *Handler) createBuilding(w http.ResponseWriter, r *http.Request) {
	p, err := h.principal(r)
	if err != nil {
		writeErr(w, http.StatusUnauthorized, err.Error())
		return
	}
	if !p.CanWriteBuilding() {
		writeErr(w, http.StatusForbidden, "forbidden")
		return
	}
	var b buildings.Building
	if err := decodeJSON(r, &b); err != nil {
		writeErr(w, http.StatusBadRequest, "invalid JSON")
		return
	}
	if b.OrganisationID == "" {
		b.OrganisationID = p.OrganisationID
	}
	if err := p.CheckOrgAccess(b.OrganisationID); err != nil && p.Role != auth.RolePlatformAdmin {
		writeErr(w, http.StatusForbidden, "cannot create building in another organisation")
		return
	}
	if err := b.ValidateAndNormalize(); err != nil {
		writeErr(w, http.StatusBadRequest, err.Error())
		return
	}
	now := h.now()
	b.ID = newUUID()
	b.CreatedAt = now
	b.UpdatedAt = now
	h.Store.mu.Lock()
	h.Store.buildings[b.ID] = b
	h.Store.mu.Unlock()
	if h.Store.DB != nil {
		_, _ = h.Store.DB.ExecContext(r.Context(),
			`INSERT INTO building (id, external_id, organisation_id, name, category, address, h3_index, roof_area_m2, roof_surface_type, runoff_coeff, capacity_litres, units_count, occupancy_count, created_at, updated_at)
			 VALUES ($1,$2,NULLIF($3,'')::uuid,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13,$14,$15) ON CONFLICT (external_id) DO NOTHING`,
			b.ID, b.ExternalID, b.OrganisationID, b.Name, string(b.Category), b.Address, b.H3Index, b.RoofAreaM2, b.RoofSurfaceType, b.RunoffCoeff, b.CapacityLitres, b.UnitsCount, b.OccupancyCount, b.CreatedAt, b.UpdatedAt)
	}
	writeJSON(w, http.StatusCreated, b)
}

func (h *Handler) listBuildings(w http.ResponseWriter, r *http.Request) {
	p, err := h.principal(r)
	if err != nil {
		writeErr(w, http.StatusUnauthorized, err.Error())
		return
	}
	includeArchived := r.URL.Query().Get("include_archived") == "true"
	h.Store.mu.RLock()
	defer h.Store.mu.RUnlock()
	items := make([]any, 0)
	for _, b := range h.Store.buildings {
		if !includeArchived && b.ArchivedAt != nil {
			continue
		}
		if err := p.CheckOrgAccess(b.OrganisationID); err != nil {
			continue
		}
		if p.CanViewPrivateBuildingDetails(b.OrganisationID) {
			items = append(items, b)
		} else {
			items = append(items, b.PublicView())
		}
	}
	writeJSON(w, http.StatusOK, map[string]any{"items": items, "count": len(items)})
}

func (h *Handler) getBuilding(w http.ResponseWriter, r *http.Request) {
	p, err := h.principal(r)
	if err != nil {
		writeErr(w, http.StatusUnauthorized, err.Error())
		return
	}
	id := r.PathValue("building_id")
	h.Store.mu.RLock()
	b, ok := h.Store.buildings[id]
	h.Store.mu.RUnlock()
	if !ok {
		writeErr(w, http.StatusNotFound, "building not found")
		return
	}
	if err := p.CheckOrgAccess(b.OrganisationID); err != nil {
		writeErr(w, http.StatusForbidden, "forbidden")
		return
	}
	if p.CanViewPrivateBuildingDetails(b.OrganisationID) {
		writeJSON(w, http.StatusOK, b)
		return
	}
	writeJSON(w, http.StatusOK, b.PublicView())
}

func (h *Handler) updateBuilding(w http.ResponseWriter, r *http.Request) {
	p, err := h.principal(r)
	if err != nil {
		writeErr(w, http.StatusUnauthorized, err.Error())
		return
	}
	if !p.CanWriteBuilding() {
		writeErr(w, http.StatusForbidden, "forbidden")
		return
	}
	id := r.PathValue("building_id")
	h.Store.mu.Lock()
	defer h.Store.mu.Unlock()
	b, ok := h.Store.buildings[id]
	if !ok {
		writeErr(w, http.StatusNotFound, "building not found")
		return
	}
	if err := p.CheckOrgAccess(b.OrganisationID); err != nil {
		writeErr(w, http.StatusForbidden, "forbidden")
		return
	}
	var patch struct {
		Name            *string             `json:"name"`
		Category        *buildings.Category `json:"category"`
		Address         *string             `json:"address"`
		RoofAreaM2      *float64            `json:"roof_area_m2"`
		RoofSurfaceType *string             `json:"roof_surface_type"`
		RunoffCoeff     *float64            `json:"runoff_coeff"`
		CapacityLitres  *float64            `json:"capacity_litres"`
		UnitsCount      *int                `json:"units_count"`
		OccupancyCount  *int                `json:"occupancy_count"`
	}
	if err := decodeJSON(r, &patch); err != nil {
		writeErr(w, http.StatusBadRequest, "invalid JSON")
		return
	}
	if patch.Name != nil {
		b.Name = *patch.Name
	}
	if patch.Category != nil {
		b.Category = *patch.Category
	}
	if patch.Address != nil {
		b.Address = *patch.Address
	}
	if patch.RoofAreaM2 != nil {
		b.RoofAreaM2 = *patch.RoofAreaM2
	}
	if patch.RoofSurfaceType != nil {
		b.RoofSurfaceType = *patch.RoofSurfaceType
	}
	if patch.RunoffCoeff != nil {
		b.RunoffCoeff = *patch.RunoffCoeff
	}
	if patch.CapacityLitres != nil {
		b.CapacityLitres = *patch.CapacityLitres
	}
	if patch.UnitsCount != nil {
		b.UnitsCount = patch.UnitsCount
	}
	if patch.OccupancyCount != nil {
		b.OccupancyCount = patch.OccupancyCount
	}
	if err := b.ValidateAndNormalize(); err != nil {
		writeErr(w, http.StatusBadRequest, err.Error())
		return
	}
	b.UpdatedAt = h.now()
	h.Store.buildings[id] = b
	writeJSON(w, http.StatusOK, b)
}

func (h *Handler) archiveBuilding(w http.ResponseWriter, r *http.Request) {
	p, err := h.principal(r)
	if err != nil {
		writeErr(w, http.StatusUnauthorized, err.Error())
		return
	}
	if !p.CanWriteBuilding() {
		writeErr(w, http.StatusForbidden, "forbidden")
		return
	}
	id := r.PathValue("building_id")
	h.Store.mu.Lock()
	defer h.Store.mu.Unlock()
	b, ok := h.Store.buildings[id]
	if !ok {
		writeErr(w, http.StatusNotFound, "building not found")
		return
	}
	if err := p.CheckOrgAccess(b.OrganisationID); err != nil {
		writeErr(w, http.StatusForbidden, "forbidden")
		return
	}
	now := h.now()
	b.ArchivedAt = &now
	b.UpdatedAt = now
	h.Store.buildings[id] = b
	writeJSON(w, http.StatusOK, b)
}

func (h *Handler) createSource(w http.ResponseWriter, r *http.Request) {
	p, err := h.principal(r)
	if err != nil {
		writeErr(w, http.StatusUnauthorized, err.Error())
		return
	}
	if !p.CanWriteBuilding() {
		writeErr(w, http.StatusForbidden, "forbidden")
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
	var src sources.WaterSource
	if err := decodeJSON(r, &src); err != nil {
		writeErr(w, http.StatusBadRequest, "invalid JSON")
		return
	}
	if !sources.IsValidSourceType(src.SourceType) || src.Name == "" {
		writeErr(w, http.StatusBadRequest, "valid source_type and name are required")
		return
	}
	now := h.now()
	src.ID = newUUID()
	src.BuildingID = bldgID
	src.OrganisationID = b.OrganisationID
	src.Active = true
	if src.MeasurementBoundary == "" {
		src.MeasurementBoundary = "building_inlet"
	}
	src.CreatedAt = now
	src.UpdatedAt = now
	h.Store.sources[src.ID] = src
	if h.Store.DB != nil {
		_, _ = h.Store.DB.ExecContext(r.Context(),
			`INSERT INTO water_sources (id, building_id, organisation_id, source_type, name, measurement_boundary, active, created_at, updated_at)
			 VALUES ($1,$2,NULLIF($3,'')::uuid,$4,$5,$6,$7,$8,$9) ON CONFLICT (id) DO NOTHING`,
			src.ID, src.BuildingID, src.OrganisationID, string(src.SourceType), src.Name, src.MeasurementBoundary, src.Active, src.CreatedAt, src.UpdatedAt)
	}
	writeJSON(w, http.StatusCreated, src)
}

func (h *Handler) listBuildingSources(w http.ResponseWriter, r *http.Request) {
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
	out := make([]sources.WaterSource, 0)
	for _, s := range h.Store.sources {
		if s.BuildingID == bldgID {
			out = append(out, s)
		}
	}
	writeJSON(w, http.StatusOK, map[string]any{"items": out, "count": len(out)})
}

func (h *Handler) listAllSources(w http.ResponseWriter, r *http.Request) {
	p, err := h.principal(r)
	if err != nil {
		writeErr(w, http.StatusUnauthorized, err.Error())
		return
	}
	srcType := r.URL.Query().Get("source_type")
	h.Store.mu.RLock()
	defer h.Store.mu.RUnlock()
	out := make([]sources.WaterSource, 0)
	for _, s := range h.Store.sources {
		if srcType != "" && string(s.SourceType) != srcType {
			continue
		}
		if err := p.CheckOrgAccess(s.OrganisationID); err != nil {
			continue
		}
		out = append(out, s)
	}
	writeJSON(w, http.StatusOK, map[string]any{"items": out, "count": len(out)})
}

func (h *Handler) createMeter(w http.ResponseWriter, r *http.Request) {
	p, err := h.principal(r)
	if err != nil {
		writeErr(w, http.StatusUnauthorized, err.Error())
		return
	}
	if !p.CanOperateDevices() {
		writeErr(w, http.StatusForbidden, "forbidden")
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
	var m sources.Meter
	if err := decodeJSON(r, &m); err != nil || m.MeterType == "" {
		writeErr(w, http.StatusBadRequest, "meter_type is required")
		return
	}
	m.ID = newUUID()
	m.BuildingID = bldgID
	m.OrganisationID = b.OrganisationID
	if m.Unit == "" {
		m.Unit = "litres"
	}
	if m.MeasurementBoundary == "" {
		m.MeasurementBoundary = "building_inlet"
	}
	if m.CalibrationVersion == "" {
		m.CalibrationVersion = "v1"
	}
	now := h.now()
	m.InstalledAt = now
	m.CreatedAt = now
	h.Store.meters[m.ID] = m
	writeJSON(w, http.StatusCreated, m)
}

func (h *Handler) listBuildingMeters(w http.ResponseWriter, r *http.Request) {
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
	out := make([]sources.Meter, 0)
	for _, m := range h.Store.meters {
		if m.BuildingID == bldgID {
			out = append(out, m)
		}
	}
	writeJSON(w, http.StatusOK, map[string]any{"items": out, "count": len(out)})
}

func (h *Handler) recordSourceMeasurement(w http.ResponseWriter, r *http.Request) {
	p, err := h.principal(r)
	if err != nil {
		writeErr(w, http.StatusUnauthorized, err.Error())
		return
	}
	if !p.CanOperateDevices() {
		writeErr(w, http.StatusForbidden, "forbidden")
		return
	}
	srcID := r.PathValue("source_id")
	h.Store.mu.Lock()
	defer h.Store.mu.Unlock()
	src, ok := h.Store.sources[srcID]
	if !ok {
		writeErr(w, http.StatusNotFound, "water source not found")
		return
	}
	if err := p.CheckOrgAccess(src.OrganisationID); err != nil {
		writeErr(w, http.StatusForbidden, "forbidden")
		return
	}
	var req struct {
		MeterID             string         `json:"meter_id"`
		DeviceID            string         `json:"device_id"`
		ReadingType         string         `json:"reading_type"`
		CumulativeValue     *float64       `json:"cumulative_value"`
		PrevCumulativeValue *float64       `json:"prev_cumulative_value"`
		VolumeLitres        float64        `json:"volume_litres"`
		Unit                string         `json:"unit"`
		MeasurementBoundary string         `json:"measurement_boundary"`
		ReadingTime         *time.Time     `json:"reading_time"`
		EvidenceSource      string         `json:"evidence_source"`
		SupplyInterrupted   bool           `json:"supply_interrupted"`
		DriftScore          *float64       `json:"drift_score"`
		CalibrationExpired  bool           `json:"calibration_expired"`
		Metadata            map[string]any `json:"metadata"`
	}
	if err := decodeJSON(r, &req); err != nil {
		writeErr(w, http.StatusBadRequest, "invalid JSON")
		return
	}
	now := h.now()
	rt := now
	if req.ReadingTime != nil {
		rt = req.ReadingTime.UTC()
	}
	vol := req.VolumeLitres
	if req.CumulativeValue != nil && req.PrevCumulativeValue != nil {
		computed, err := sources.ComputeExtractionFromCumulative(*req.PrevCumulativeValue, *req.CumulativeValue, 1.0, 0.0)
		if err != nil {
			writeErr(w, http.StatusUnprocessableEntity, err.Error())
			return
		}
		vol = computed
	}

	devEnrolled, devRevoked := true, false
	if req.DeviceID != "" {
		dev, exists := h.Store.devices[req.DeviceID]
		devEnrolled = exists
		devRevoked = exists && dev.RevokedAt != nil
	}
	vRes := verification.VerifySourceMeasurement(verification.SourceVerificationInput{
		BuildingID:          src.BuildingID,
		OrganisationID:      src.OrganisationID,
		SourceType:          string(src.SourceType),
		DeviceID:            req.DeviceID,
		MeterID:             req.MeterID,
		DeviceEnrolled:      devEnrolled,
		DeviceRevoked:       devRevoked,
		SignatureValid:      true,
		FreshnessValid:      true,
		Unit:                req.Unit,
		VolumeLitres:        vol,
		CalibrationExpired:  req.CalibrationExpired,
		DriftScore:          req.DriftScore,
		SupplyInterrupted:   req.SupplyInterrupted,
		ObservedAt:          rt,
		MeasurementBoundary: req.MeasurementBoundary,
	}, now)

	boundary := req.MeasurementBoundary
	if boundary == "" {
		boundary = src.MeasurementBoundary
	}
	sm := sources.SourceMeasurement{
		ID:                  newUUID(),
		BuildingID:          src.BuildingID,
		OrganisationID:      src.OrganisationID,
		WaterSourceID:       src.ID,
		MeterID:             req.MeterID,
		DeviceID:            req.DeviceID,
		SourceType:          src.SourceType,
		ReadingType:         req.ReadingType,
		CumulativeValue:     req.CumulativeValue,
		VolumeLitres:        vol,
		Unit:                "litres",
		MeasurementBoundary: boundary,
		ReadingTime:         rt,
		ReceivedAt:          now,
		EvidenceSource:      req.EvidenceSource,
		VerificationState:   vRes.Decision,
		VerificationReason:  strings.Join(vRes.ReasonCodes, ","),
		ConfidenceScore:     vRes.Confidence,
		Metadata:            req.Metadata,
	}
	vRes.Evidence.ID = newUUID()
	vRes.Evidence.EntityID = sm.ID
	h.Store.measurements = append(h.Store.measurements, sm)
	h.Store.evidence = append(h.Store.evidence, vRes.Evidence)
	if req.DeviceID != "" {
		dh := h.Store.health[req.DeviceID]
		dh.DeviceID = req.DeviceID
		dh.BuildingID = src.BuildingID
		dh.LastSeenAt = &now
		dh.DriftScore = req.DriftScore
		dh.HealthStatus = sensors.ClassifyHealth(dh, devRevoked, now, 2*time.Hour)
		dh.UpdatedAt = now
		h.Store.health[req.DeviceID] = dh
	}
	writeJSON(w, http.StatusCreated, map[string]any{"measurement": sm, "evidence": vRes.Evidence})
}

func (h *Handler) recordTankerDelivery(w http.ResponseWriter, r *http.Request) {
	p, err := h.principal(r)
	if err != nil {
		writeErr(w, http.StatusUnauthorized, err.Error())
		return
	}
	if !p.CanOperateDevices() {
		writeErr(w, http.StatusForbidden, "forbidden")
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
	var td sources.TankerDelivery
	if err := decodeJSON(r, &td); err != nil || td.DeliveryRef == "" {
		writeErr(w, http.StatusBadRequest, "delivery_ref and claimed_litres are required")
		return
	}
	if err := sources.EvaluateTankerDelivery(&td, 0.05); err != nil {
		writeErr(w, http.StatusBadRequest, err.Error())
		return
	}
	now := h.now()
	td.ID = newUUID()
	td.BuildingID = bldgID
	td.OrganisationID = b.OrganisationID
	if td.DeliveryTime.IsZero() {
		td.DeliveryTime = now
	}
	td.CreatedAt = now
	h.Store.deliveries = append(h.Store.deliveries, td)

	if td.WaterSourceID != "" {
		acceptedVol := td.ClaimedLitres
		if td.MeasuredLitres != nil {
			acceptedVol = *td.MeasuredLitres
		} else if td.TankDeltaLitres != nil {
			acceptedVol = *td.TankDeltaLitres
		}
		h.Store.measurements = append(h.Store.measurements, sources.SourceMeasurement{
			ID:                  newUUID(),
			BuildingID:          bldgID,
			OrganisationID:      b.OrganisationID,
			WaterSourceID:       td.WaterSourceID,
			SourceType:          sources.SourceTanker,
			ReadingType:         "tanker_delivery",
			VolumeLitres:        acceptedVol,
			Unit:                "litres",
			MeasurementBoundary: "building_inlet",
			ReadingTime:         td.DeliveryTime,
			ReceivedAt:          now,
			EvidenceSource:      td.DiscrepancyStatus,
			VerificationState:   td.VerificationState,
			VerificationReason:  td.DiscrepancyStatus,
			ConfidenceScore:     0.9,
		})
	}
	writeJSON(w, http.StatusCreated, td)
}

func (h *Handler) listTankerDeliveries(w http.ResponseWriter, r *http.Request) {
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
	out := make([]sources.TankerDelivery, 0)
	for _, d := range h.Store.deliveries {
		if d.BuildingID == bldgID {
			out = append(out, d)
		}
	}
	writeJSON(w, http.StatusOK, map[string]any{"items": out, "count": len(out)})
}

func (h *Handler) createTank(w http.ResponseWriter, r *http.Request) {
	p, err := h.principal(r)
	if err != nil {
		writeErr(w, http.StatusUnauthorized, err.Error())
		return
	}
	if !p.CanWriteBuilding() {
		writeErr(w, http.StatusForbidden, "forbidden")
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
	var tk tanks.Tank
	if err := decodeJSON(r, &tk); err != nil {
		writeErr(w, http.StatusBadRequest, "invalid JSON")
		return
	}
	tk.BuildingID = bldgID
	tk.OrganisationID = b.OrganisationID
	if err := tk.Validate(); err != nil {
		writeErr(w, http.StatusBadRequest, err.Error())
		return
	}
	now := h.now()
	tk.ID = newUUID()
	tk.Active = true
	tk.CreatedAt = now
	tk.UpdatedAt = now
	h.Store.tanks[tk.ID] = tk
	if h.Store.DB != nil {
		_, _ = h.Store.DB.ExecContext(r.Context(),
			`INSERT INTO tanks (id, building_id, organisation_id, name, category, geometry_type, capacity_litres, length_m, width_m, height_m, radius_m, active, created_at, updated_at)
			 VALUES ($1,$2,NULLIF($3,'')::uuid,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13,$14) ON CONFLICT (id) DO NOTHING`,
			tk.ID, tk.BuildingID, tk.OrganisationID, tk.Name, string(tk.Category), string(tk.GeometryType), tk.CapacityLitres, tk.LengthM, tk.WidthM, tk.HeightM, tk.RadiusM, tk.Active, tk.CreatedAt, tk.UpdatedAt)
	}
	writeJSON(w, http.StatusCreated, tk)
}

func (h *Handler) listBuildingTanks(w http.ResponseWriter, r *http.Request) {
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
	out := make([]tanks.Tank, 0)
	for _, tk := range h.Store.tanks {
		if tk.BuildingID == bldgID {
			out = append(out, tk)
		}
	}
	writeJSON(w, http.StatusOK, map[string]any{"items": out, "count": len(out)})
}

func (h *Handler) recordTankLevel(w http.ResponseWriter, r *http.Request) {
	p, err := h.principal(r)
	if err != nil {
		writeErr(w, http.StatusUnauthorized, err.Error())
		return
	}
	if !p.CanOperateDevices() {
		writeErr(w, http.StatusForbidden, "forbidden")
		return
	}
	tankID := r.PathValue("tank_id")
	h.Store.mu.Lock()
	defer h.Store.mu.Unlock()
	tk, ok := h.Store.tanks[tankID]
	if !ok {
		writeErr(w, http.StatusNotFound, "tank not found")
		return
	}
	if err := p.CheckOrgAccess(tk.OrganisationID); err != nil {
		writeErr(w, http.StatusForbidden, "forbidden")
		return
	}
	var req struct {
		LevelM      float64    `json:"level_m"`
		DeviceID    string     `json:"device_id"`
		ReadingTime *time.Time `json:"reading_time"`
	}
	if err := decodeJSON(r, &req); err != nil {
		writeErr(w, http.StatusBadRequest, "invalid JSON")
		return
	}
	vol, ovf, err := tk.LevelToVolumeLitres(req.LevelM)
	if err != nil {
		writeErr(w, http.StatusBadRequest, err.Error())
		return
	}
	now := h.now()
	rt := now
	if req.ReadingTime != nil {
		rt = req.ReadingTime.UTC()
	}
	lr := tanks.LevelReading{
		ID:                 newUUID(),
		TankID:             tk.ID,
		BuildingID:         tk.BuildingID,
		DeviceID:           req.DeviceID,
		LevelM:             req.LevelM,
		VolumeLitres:       vol,
		OverflowLitres:     ovf,
		ReadingTime:        rt,
		VerificationState:  "ACCEPT",
		CalibrationVersion: "v1",
		CreatedAt:          now,
	}
	h.Store.tankLevels = append(h.Store.tankLevels, lr)
	writeJSON(w, http.StatusCreated, lr)
}

func (h *Handler) listTankLevels(w http.ResponseWriter, r *http.Request) {
	p, err := h.principal(r)
	if err != nil {
		writeErr(w, http.StatusUnauthorized, err.Error())
		return
	}
	tankID := r.PathValue("tank_id")
	h.Store.mu.RLock()
	defer h.Store.mu.RUnlock()
	tk, ok := h.Store.tanks[tankID]
	if !ok {
		writeErr(w, http.StatusNotFound, "tank not found")
		return
	}
	if err := p.CheckOrgAccess(tk.OrganisationID); err != nil {
		writeErr(w, http.StatusForbidden, "forbidden")
		return
	}
	out := make([]tanks.LevelReading, 0)
	for _, lr := range h.Store.tankLevels {
		if lr.TankID == tankID {
			out = append(out, lr)
		}
	}
	writeJSON(w, http.StatusOK, map[string]any{"items": out, "count": len(out)})
}

func (h *Handler) recordConsumption(w http.ResponseWriter, r *http.Request) {
	p, err := h.principal(r)
	if err != nil {
		writeErr(w, http.StatusUnauthorized, err.Error())
		return
	}
	if !p.CanOperateDevices() {
		writeErr(w, http.StatusForbidden, "forbidden")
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
	var req ConsumptionRecord
	if err := decodeJSON(r, &req); err != nil || req.VolumeLitres < 0 {
		writeErr(w, http.StatusBadRequest, "non-negative volume_litres is required")
		return
	}
	now := h.now()
	req.ID = newUUID()
	req.BuildingID = bldgID
	req.OrganisationID = b.OrganisationID
	if req.ReadingTime.IsZero() {
		req.ReadingTime = now
	}
	if req.MeasurementBoundary == "" {
		req.MeasurementBoundary = "building_consumption"
	}
	if req.VerificationState == "" {
		req.VerificationState = "ACCEPT"
	}
	req.CreatedAt = now
	h.Store.consumption = append(h.Store.consumption, req)
	writeJSON(w, http.StatusCreated, req)
}

func (h *Handler) reconcileBuilding(w http.ResponseWriter, r *http.Request) {
	p, err := h.principal(r)
	if err != nil {
		writeErr(w, http.StatusUnauthorized, err.Error())
		return
	}
	bldgID := r.PathValue("building_id")
	var req struct {
		PeriodType  accounting.PeriodType `json:"period_type"`
		PeriodStart *time.Time            `json:"period_start"`
		PeriodEnd   *time.Time            `json:"period_end"`
	}
	_ = decodeJSON(r, &req)
	if req.PeriodType == "" {
		req.PeriodType = accounting.PeriodDaily
	}
	now := h.now()
	pEnd := now
	if req.PeriodEnd != nil {
		pEnd = req.PeriodEnd.UTC()
	}
	pStart := pEnd.Add(-24 * time.Hour)
	if req.PeriodType == accounting.PeriodHourly {
		pStart = pEnd.Add(-time.Hour)
	} else if req.PeriodType == accounting.PeriodMonthly {
		pStart = pEnd.Add(-30 * 24 * time.Hour)
	}
	if req.PeriodStart != nil {
		pStart = req.PeriodStart.UTC()
	}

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

	var inflows []accounting.InflowItem
	seenSources := map[string]bool{}
	for _, m := range h.Store.measurements {
		if m.BuildingID == bldgID && !m.ReadingTime.Before(pStart) && !m.ReadingTime.After(pEnd) {
			seenSources[m.WaterSourceID] = true
			inflows = append(inflows, accounting.InflowItem{
				ID:                  m.ID,
				SourceType:          string(m.SourceType),
				MeasurementBoundary: m.MeasurementBoundary,
				VolumeLitres:        m.VolumeLitres,
				VerificationState:   m.VerificationState,
			})
		}
	}
	var outflows []accounting.OutflowItem
	for _, c := range h.Store.consumption {
		if c.BuildingID == bldgID && !c.ReadingTime.Before(pStart) && !c.ReadingTime.After(pEnd) {
			outflows = append(outflows, accounting.OutflowItem{
				ID:                  c.ID,
				ConsumptionLitres:   c.VolumeLitres,
				KnownOutflowLitres:  c.KnownOutflowLitres,
				ConfirmedLossLitres: c.ConfirmedLossLitres,
				MeasurementBoundary: c.MeasurementBoundary,
				VerificationState:   c.VerificationState,
			})
		}
	}

	var openStorage, closeStorage, overflowL float64
	var hasOpen, hasClose bool
	for _, tk := range h.Store.tanks {
		if tk.BuildingID != bldgID {
			continue
		}
		var first, last *tanks.LevelReading
		for i := range h.Store.tankLevels {
			lr := &h.Store.tankLevels[i]
			if lr.TankID != tk.ID {
				continue
			}
			if !lr.ReadingTime.After(pEnd) {
				if first == nil || lr.ReadingTime.Before(first.ReadingTime) {
					first = lr
				}
				if last == nil || lr.ReadingTime.After(last.ReadingTime) {
					last = lr
				}
				if !lr.ReadingTime.Before(pStart) {
					overflowL += lr.OverflowLitres
				}
			}
		}
		if first != nil {
			hasOpen = true
			openStorage += first.VolumeLitres
		}
		if last != nil {
			hasClose = true
			closeStorage += last.VolumeLitres
		}
	}

	expectedSources := 0
	for _, s := range h.Store.sources {
		if s.BuildingID == bldgID && s.Active {
			expectedSources++
		}
	}

	acc := accounting.Reconcile(accounting.ReconcileInput{
		BuildingID:             bldgID,
		OrganisationID:         b.OrganisationID,
		PeriodType:             req.PeriodType,
		PeriodStart:            pStart,
		PeriodEnd:              pEnd,
		HasOpeningStorage:      hasOpen,
		OpeningStorageLitres:   openStorage,
		HasClosingStorage:      hasClose,
		ClosingStorageLitres:   closeStorage,
		MeasuredOverflowLitres: overflowL,
		Inflows:                inflows,
		Outflows:               outflows,
		ExpectedSourcesCount:   expectedSources,
		ReportingSourcesCount:  len(seenSources),
	}, now)
	acc.ID = newUUID()
	h.Store.accounts = append(h.Store.accounts, acc)
	if h.Store.DB != nil {
		_, _ = h.Store.DB.ExecContext(r.Context(),
			`INSERT INTO water_accounts (id, building_id, organisation_id, period_type, period_start, period_end, opening_storage_litres, municipal_inflow_litres, borewell_inflow_litres, tanker_inflow_litres, rainwater_inflow_litres, total_inflow_litres, consumption_litres, known_outflow_litres, measured_overflow_litres, confirmed_loss_litres, closing_storage_litres, unexplained_diff_litres, status, data_completeness, uncertainty_litres, is_simulated, computed_at)
			 VALUES ($1,$2,NULLIF($3,'')::uuid,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13,$14,$15,$16,$17,$18,$19,$20,$21,$22,$23) ON CONFLICT (id) DO NOTHING`,
			acc.ID, acc.BuildingID, acc.OrganisationID, string(acc.PeriodType), acc.PeriodStart, acc.PeriodEnd, acc.OpeningStorageLitres, acc.MunicipalInflowLitres, acc.BorewellInflowLitres, acc.TankerInflowLitres, acc.RainwaterInflowLitres, acc.TotalInflowLitres, acc.ConsumptionLitres, acc.KnownOutflowLitres, acc.MeasuredOverflowLitres, acc.ConfirmedLossLitres, acc.ClosingStorageLitres, acc.UnexplainedDiffLitres, string(acc.Status), acc.DataCompleteness, acc.UncertaintyLitres, acc.IsSimulated, acc.ComputedAt)
	}
	writeJSON(w, http.StatusOK, acc)
}

func (h *Handler) getWaterAccounts(w http.ResponseWriter, r *http.Request) {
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
	out := make([]accounting.WaterAccount, 0)
	for _, a := range h.Store.accounts {
		if a.BuildingID == bldgID {
			out = append(out, a)
		}
	}
	writeJSON(w, http.StatusOK, map[string]any{"items": out, "count": len(out)})
}

func (h *Handler) listVerificationEvidence(w http.ResponseWriter, r *http.Request) {
	p, err := h.principal(r)
	if err != nil {
		writeErr(w, http.StatusUnauthorized, err.Error())
		return
	}
	bldgID := r.URL.Query().Get("building_id")
	limit := parseLimit(r, 100, 500)
	h.Store.mu.RLock()
	defer h.Store.mu.RUnlock()
	out := make([]verification.EvidenceRecord, 0)
	for i := len(h.Store.evidence) - 1; i >= 0 && len(out) < limit; i-- {
		ev := h.Store.evidence[i]
		if bldgID != "" && ev.BuildingID != bldgID {
			continue
		}
		if err := p.CheckOrgAccess(ev.OrganisationID); err != nil {
			continue
		}
		out = append(out, ev)
	}
	writeJSON(w, http.StatusOK, map[string]any{"items": out, "count": len(out)})
}

func (h *Handler) enrollDevice(w http.ResponseWriter, r *http.Request) {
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
		ID           string `json:"id"`
		BuildingID   string `json:"building_id"`
		PublicKeyB64 string `json:"public_key_base64"`
	}
	if err := decodeJSON(r, &req); err != nil || req.ID == "" || req.BuildingID == "" || req.PublicKeyB64 == "" {
		writeErr(w, http.StatusBadRequest, "id, building_id, and public_key_base64 are required")
		return
	}
	pub, err := base64.StdEncoding.DecodeString(req.PublicKeyB64)
	if err != nil || len(pub) != ed25519.PublicKeySize {
		writeErr(w, http.StatusBadRequest, "public_key_base64 must be a 32-byte base64 Ed25519 public key")
		return
	}
	h.Store.mu.Lock()
	defer h.Store.mu.Unlock()
	b, ok := h.Store.buildings[req.BuildingID]
	if !ok {
		writeErr(w, http.StatusNotFound, "building not found")
		return
	}
	if err := p.CheckOrgAccess(b.OrganisationID); err != nil {
		writeErr(w, http.StatusForbidden, "forbidden")
		return
	}
	now := h.now()
	dev := sensors.DeviceRecord{
		ID:             req.ID,
		BuildingID:     req.BuildingID,
		OrganisationID: b.OrganisationID,
		PublicKeyB64:   req.PublicKeyB64,
		CreatedAt:      now,
	}
	h.Store.devices[dev.ID] = dev
	h.Store.health[dev.ID] = sensors.DeviceHealth{
		DeviceID:     dev.ID,
		BuildingID:   dev.BuildingID,
		HealthStatus: sensors.HealthUnknown,
		UpdatedAt:    now,
	}
	if h.Store.DB != nil {
		_, _ = h.Store.DB.ExecContext(r.Context(),
			`INSERT INTO device (id, building_id, public_key, created_at) VALUES ($1,$2,$3,$4) ON CONFLICT (id) DO UPDATE SET public_key=EXCLUDED.public_key`,
			dev.ID, dev.BuildingID, pub, now)
	}
	writeJSON(w, http.StatusCreated, dev)
}

func (h *Handler) listDevices(w http.ResponseWriter, r *http.Request) {
	p, err := h.principal(r)
	if err != nil {
		writeErr(w, http.StatusUnauthorized, err.Error())
		return
	}
	h.Store.mu.RLock()
	defer h.Store.mu.RUnlock()
	out := make([]sensors.DeviceRecord, 0)
	for _, d := range h.Store.devices {
		if err := p.CheckOrgAccess(d.OrganisationID); err != nil {
			continue
		}
		out = append(out, d)
	}
	writeJSON(w, http.StatusOK, map[string]any{"items": out, "count": len(out)})
}

func (h *Handler) revokeDevice(w http.ResponseWriter, r *http.Request) {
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
	now := h.now()
	dev.RevokedAt = &now
	h.Store.devices[devID] = dev
	dh := h.Store.health[devID]
	dh.DeviceID = devID
	dh.BuildingID = dev.BuildingID
	dh.HealthStatus = sensors.HealthRevoked
	dh.UpdatedAt = now
	h.Store.health[devID] = dh
	if h.Store.DB != nil {
		_, _ = h.Store.DB.ExecContext(r.Context(), `UPDATE device SET revoked_at=$2 WHERE id=$1`, devID, now)
	}
	writeJSON(w, http.StatusOK, dev)
}

func (h *Handler) getDeviceHealth(w http.ResponseWriter, r *http.Request) {
	p, err := h.principal(r)
	if err != nil {
		writeErr(w, http.StatusUnauthorized, err.Error())
		return
	}
	devID := r.PathValue("device_id")
	h.Store.mu.RLock()
	defer h.Store.mu.RUnlock()
	dev, ok := h.Store.devices[devID]
	if !ok {
		writeErr(w, http.StatusNotFound, "device not found")
		return
	}
	if err := p.CheckOrgAccess(dev.OrganisationID); err != nil {
		writeErr(w, http.StatusForbidden, "forbidden")
		return
	}
	dh := h.Store.health[devID]
	dh.HealthStatus = sensors.ClassifyHealth(dh, dev.RevokedAt != nil, h.now(), 2*time.Hour)
	writeJSON(w, http.StatusOK, dh)
}

func (h *Handler) updateDeviceHealth(w http.ResponseWriter, r *http.Request) {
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
	var req struct {
		BatteryPct            *float64   `json:"battery_pct"`
		DriftScore            *float64   `json:"drift_score"`
		MissingReadingCount   *int       `json:"missing_reading_count"`
		InvalidSignatureCount *int       `json:"invalid_signature_count"`
		CalibrationDueAt      *time.Time `json:"calibration_due_at"`
		Notes                 string     `json:"notes"`
	}
	if err := decodeJSON(r, &req); err != nil {
		writeErr(w, http.StatusBadRequest, "invalid JSON")
		return
	}
	now := h.now()
	dh := h.Store.health[devID]
	dh.DeviceID = devID
	dh.BuildingID = dev.BuildingID
	dh.LastSeenAt = &now
	if req.BatteryPct != nil {
		dh.BatteryPct = req.BatteryPct
	}
	if req.DriftScore != nil {
		dh.DriftScore = req.DriftScore
	}
	if req.MissingReadingCount != nil {
		dh.MissingReadingCount = *req.MissingReadingCount
	}
	if req.InvalidSignatureCount != nil {
		dh.InvalidSignatureCount = *req.InvalidSignatureCount
	}
	if req.CalibrationDueAt != nil {
		dh.CalibrationDueAt = req.CalibrationDueAt
	}
	if req.Notes != "" {
		dh.Notes = req.Notes
	}
	dh.HealthStatus = sensors.ClassifyHealth(dh, dev.RevokedAt != nil, now, 2*time.Hour)
	dh.UpdatedAt = now
	h.Store.health[devID] = dh
	writeJSON(w, http.StatusOK, dh)
}

func (h *Handler) createMaintenance(w http.ResponseWriter, r *http.Request) {
	p, err := h.principal(r)
	if err != nil {
		writeErr(w, http.StatusUnauthorized, err.Error())
		return
	}
	if !p.CanOperateDevices() {
		writeErr(w, http.StatusForbidden, "forbidden")
		return
	}
	var rec sensors.MaintenanceRecord
	if err := decodeJSON(r, &rec); err != nil || rec.BuildingID == "" || rec.RecordType == "" {
		writeErr(w, http.StatusBadRequest, "building_id and record_type are required")
		return
	}
	h.Store.mu.Lock()
	defer h.Store.mu.Unlock()
	b, ok := h.Store.buildings[rec.BuildingID]
	if !ok {
		writeErr(w, http.StatusNotFound, "building not found")
		return
	}
	if err := p.CheckOrgAccess(b.OrganisationID); err != nil {
		writeErr(w, http.StatusForbidden, "forbidden")
		return
	}
	now := h.now()
	rec.ID = newUUID()
	rec.OrganisationID = b.OrganisationID
	if rec.PerformedAt.IsZero() {
		rec.PerformedAt = now
	}
	rec.CreatedAt = now
	h.Store.maintenance = append(h.Store.maintenance, rec)
	writeJSON(w, http.StatusCreated, rec)
}

func (h *Handler) listMaintenance(w http.ResponseWriter, r *http.Request) {
	p, err := h.principal(r)
	if err != nil {
		writeErr(w, http.StatusUnauthorized, err.Error())
		return
	}
	bldgID := r.URL.Query().Get("building_id")
	h.Store.mu.RLock()
	defer h.Store.mu.RUnlock()
	out := make([]sensors.MaintenanceRecord, 0)
	for _, m := range h.Store.maintenance {
		if bldgID != "" && m.BuildingID != bldgID {
			continue
		}
		if err := p.CheckOrgAccess(m.OrganisationID); err != nil {
			continue
		}
		out = append(out, m)
	}
	writeJSON(w, http.StatusOK, map[string]any{"items": out, "count": len(out)})
}

func parseLimit(r *http.Request, def, max int) int {
	if s := r.URL.Query().Get("limit"); s != "" {
		if v, err := strconv.Atoi(s); err == nil && v > 0 {
			if v > max {
				return max
			}
			return v
		}
	}
	return def
}
