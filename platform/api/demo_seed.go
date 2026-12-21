package api

import (
	"crypto/ed25519"
	"encoding/base64"
	"fmt"
	"math"
	"net/http"
	"time"

	h3 "github.com/uber/h3-go/v4"

	"hydroledger-prototype/hydroledger/verifier/spatial"
	"hydroledger-prototype/platform/accounting"
	"hydroledger-prototype/platform/auth"
	"hydroledger-prototype/platform/bank"
	"hydroledger-prototype/platform/buildings"
	"hydroledger-prototype/platform/credits"
	"hydroledger-prototype/platform/sensors"
	"hydroledger-prototype/platform/sources"
	"hydroledger-prototype/platform/tanks"
)

func (h *Handler) seedDemo100(w http.ResponseWriter, r *http.Request) {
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
		Count int `json:"count"`
	}
	_ = decodeJSON(r, &req)
	target := req.Count
	if target <= 0 || target > 100 {
		target = 100
	}

	now := h.now()
	h.Store.mu.Lock()
	defer h.Store.mu.Unlock()

	orgID := "00000000-0000-4000-8000-000000000100"
	if _, exists := h.Store.orgs[orgID]; !exists {
		org := auth.Organisation{
			ID: orgID, Name: "Hyderabad Smart Water Pilot", Slug: "hyd-water-pilot",
			CreatedAt: now, UpdatedAt: now,
		}
		h.Store.orgs[orgID] = org
		if h.Store.DB != nil {
			_, _ = h.Store.DB.ExecContext(r.Context(),
				`INSERT INTO organisations (id, name, slug, created_at, updated_at) VALUES ($1,$2,$3,$4,$5) ON CONFLICT (slug) DO NOTHING`,
				org.ID, org.Name, org.Slug, org.CreatedAt, org.UpdatedAt)
		}
	}

	centerCell, _ := spatial.CellAt(17.4435, 78.3772, 9)
	cells := []string{centerCell}
	if disk, err := h3.CellFromString(centerCell).GridDisk(3); err == nil {
		for _, c := range disk {
			if s := c.String(); s != centerCell {
				cells = append(cells, s)
			}
		}
	}

	cats := []buildings.Category{
		buildings.CategoryResidentialApartment,
		buildings.CategoryCommercial,
		buildings.CategoryEducational,
		buildings.CategoryIndustrial,
		buildings.CategoryGovernment,
		buildings.CategoryIndividualResidential,
	}

	createdBuildings := 0
	surplusCount := 0
	demandCount := 0

	for i := 1; i <= target; i++ {
		extID := fmt.Sprintf("HYD-BLDG-%03d", i)
		var existingBldg *buildings.Building
		for _, existing := range h.Store.buildings {
			if existing.ExternalID == extID {
				copyB := existing
				existingBldg = &copyB
				break
			}
		}
		hasSources := false
		if existingBldg != nil {
			for _, s := range h.Store.sources {
				if s.BuildingID == existingBldg.ID {
					hasSources = true
					break
				}
			}
			if hasSources {
				continue
			}
		}

		cell := cells[(i-1)%len(cells)]
		lat := 17.410 + float64(i%10)*0.006
		lng := 78.345 + float64(i/10)*0.006
		roofM2 := 180.0 + float64((i%8)*75)
		capL := 15000.0 + float64((i%5)*10000)
		bID := newUUID()
		var b buildings.Building
		if existingBldg != nil {
			b = *existingBldg
			bID = b.ID
			if b.CapacityLitres > 0 {
				capL = b.CapacityLitres
			}
			if b.RoofAreaM2 > 0 {
				roofM2 = b.RoofAreaM2
			}
		} else {
			b = buildings.Building{
				ID:              bID,
				ExternalID:      extID,
				OrganisationID:  orgID,
				Name:            fmt.Sprintf("Hyderabad Block %03d (%s)", i, cats[i%len(cats)]),
				Category:        cats[i%len(cats)],
				Address:         fmt.Sprintf("Plot %d, HITEC-Madhapur Ward %d, Hyderabad", i, (i%6)+1),
				Latitude:        &lat,
				Longitude:       &lng,
				H3Index:         cell,
				RoofAreaM2:      roofM2,
				RoofSurfaceType: "concrete",
				RunoffCoeff:     0.85,
				CapacityLitres:  capL,
				CreatedAt:       now,
				UpdatedAt:       now,
			}
			h.Store.buildings[bID] = b
			createdBuildings++

			if h.Store.DB != nil {
				_, _ = h.Store.DB.ExecContext(r.Context(),
					`INSERT INTO building (id, external_id, organisation_id, name, category, address, h3_index, roof_area_m2, roof_surface_type, runoff_coeff, capacity_litres, created_at, updated_at)
					 VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13) ON CONFLICT (external_id) DO NOTHING`,
					b.ID, b.ExternalID, orgID, b.Name, string(b.Category), b.Address, b.H3Index, b.RoofAreaM2, b.RoofSurfaceType, b.RunoffCoeff, b.CapacityLitres, now, now)
			}
		}

		srcTypes := []sources.SourceType{sources.SourceMunicipal, sources.SourceBorewell, sources.SourceTanker, sources.SourceRainwater}
		var rwhSrcID string
		for _, st := range srcTypes {
			sID := newUUID()
			ws := sources.WaterSource{
				ID: sID, BuildingID: bID, OrganisationID: orgID, SourceType: st,
				Name: fmt.Sprintf("%s-%s", extID, st), MeasurementBoundary: "building_inlet",
				Active: true, CreatedAt: now, UpdatedAt: now,
			}
			h.Store.sources[sID] = ws
			if h.Store.DB != nil {
				_, _ = h.Store.DB.ExecContext(r.Context(),
					`INSERT INTO water_sources (id, building_id, organisation_id, source_type, name, measurement_boundary, active, created_at, updated_at)
					 VALUES ($1,$2,NULLIF($3,'')::uuid,$4,$5,$6,$7,$8,$9) ON CONFLICT (id) DO NOTHING`,
					ws.ID, ws.BuildingID, ws.OrganisationID, string(ws.SourceType), ws.Name, ws.MeasurementBoundary, ws.Active, ws.CreatedAt, ws.UpdatedAt)
			}
			if st == sources.SourceRainwater {
				rwhSrcID = sID
			}
		}

		lenM, widM, hM := 4.0, 2.5, capL/10000.0
		tkID := newUUID()
		tk := tanks.Tank{
			ID: tkID, BuildingID: bID, OrganisationID: orgID,
			Name: "UG Sump", Category: tanks.CategoryUnderground, GeometryType: tanks.GeometryRectangular,
			CapacityLitres: capL, LengthM: &lenM, WidthM: &widM, HeightM: &hM, Active: true, CreatedAt: now, UpdatedAt: now,
		}
		h.Store.tanks[tkID] = tk
		if h.Store.DB != nil {
			_, _ = h.Store.DB.ExecContext(r.Context(),
				`INSERT INTO tanks (id, building_id, organisation_id, name, category, geometry_type, capacity_litres, length_m, width_m, height_m, active, created_at, updated_at)
				 VALUES ($1,$2,NULLIF($3,'')::uuid,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13) ON CONFLICT (id) DO NOTHING`,
				tk.ID, tk.BuildingID, tk.OrganisationID, tk.Name, string(tk.Category), string(tk.GeometryType), tk.CapacityLitres, tk.LengthM, tk.WidthM, tk.HeightM, tk.Active, tk.CreatedAt, tk.UpdatedAt)
		}

		pub, _, _ := ed25519.GenerateKey(nil)
		devID := fmt.Sprintf("dev-hyd-%03d", i)
		h.Store.devices[devID] = sensors.DeviceRecord{
			ID: devID, BuildingID: bID, OrganisationID: orgID,
			PublicKeyB64: base64.StdEncoding.EncodeToString(pub), CreatedAt: now,
		}
		dh := sensors.DeviceHealth{
			DeviceID: devID, BuildingID: bID, LastSeenAt: &now, UpdatedAt: now,
		}
		if i%12 == 0 {
			drift := 0.25
			dh.DriftScore = &drift
		}
		dh.HealthStatus = sensors.ClassifyHealth(dh, false, now, 2*time.Hour)
		h.Store.health[devID] = dh
		if h.Store.DB != nil {
			_, _ = h.Store.DB.ExecContext(r.Context(),
				`INSERT INTO device (id, building_id, public_key, created_at) VALUES ($1,$2,$3,$4) ON CONFLICT (id) DO NOTHING`,
				devID, bID, pub, now)
		}

		muniL := 1800.0 + float64((i%4)*400)
		boreL := 600.0 + float64((i%3)*300)
		rwhL := roofM2 * 14.0 * 0.85
		tankerL := 0.0
		if i%5 == 0 {
			tankerL = 2000.0
		}
		openL := capL * 0.55
		consL := 3200.0 + float64((i%5)*500)
		closeL := math.Max(1000, math.Min(capL, openL+muniL+boreL+rwhL+tankerL-consL))

		h.Store.tankLevels = append(h.Store.tankLevels,
			tanks.LevelReading{ID: newUUID(), TankID: tkID, BuildingID: bID, DeviceID: devID, LevelM: openL / 10000.0, VolumeLitres: openL, ReadingTime: now.Add(-24 * time.Hour), VerificationState: "ACCEPT", IsSimulated: true, CreatedAt: now},
			tanks.LevelReading{ID: newUUID(), TankID: tkID, BuildingID: bID, DeviceID: devID, LevelM: closeL / 10000.0, VolumeLitres: closeL, ReadingTime: now, VerificationState: "ACCEPT", IsSimulated: true, CreatedAt: now},
		)

		verState := "ACCEPT"
		if i%15 == 0 {
			verState = "PROVISIONAL_ESCROW"
		}
		h.Store.measurements = append(h.Store.measurements, sources.SourceMeasurement{
			ID: newUUID(), BuildingID: bID, OrganisationID: orgID, WaterSourceID: rwhSrcID, DeviceID: devID,
			SourceType: sources.SourceRainwater, ReadingType: "interval_volume", VolumeLitres: rwhL,
			Unit: "litres", MeasurementBoundary: "building_inlet", ReadingTime: now.Add(-1 * time.Hour),
			ReceivedAt: now, EvidenceSource: "demo_seed", VerificationState: verState, VerificationReason: "DEMO_SEED_VERIFIED",
			ConfidenceScore: 0.95, IsSimulated: true,
		})

		acc := accounting.Reconcile(accounting.ReconcileInput{
			BuildingID: bID, OrganisationID: orgID, PeriodType: accounting.PeriodDaily,
			PeriodStart: now.Add(-24 * time.Hour), PeriodEnd: now,
			HasOpeningStorage: true, OpeningStorageLitres: openL,
			HasClosingStorage: true, ClosingStorageLitres: closeL,
			ExpectedSourcesCount: 3, ReportingSourcesCount: 3, IsSimulated: true,
			Inflows: []accounting.InflowItem{
				{SourceType: "municipal", MeasurementBoundary: "building_inlet", VolumeLitres: muniL, VerificationState: "ACCEPT"},
				{SourceType: "borewell", MeasurementBoundary: "building_inlet", VolumeLitres: boreL, VerificationState: "ACCEPT"},
				{SourceType: "tanker", MeasurementBoundary: "building_inlet", VolumeLitres: tankerL, VerificationState: "ACCEPT"},
				{SourceType: "rainwater", MeasurementBoundary: "building_inlet", VolumeLitres: rwhL, VerificationState: verState},
			},
			Outflows: []accounting.OutflowItem{
				{ConsumptionLitres: consL, VerificationState: "ACCEPT"},
			},
		}, now)
		acc.ID = newUUID()
		h.Store.accounts = append(h.Store.accounts, acc)
		if h.Store.DB != nil {
			_, _ = h.Store.DB.ExecContext(r.Context(),
				`INSERT INTO water_accounts (id, building_id, organisation_id, period_type, period_start, period_end, opening_storage_litres, municipal_inflow_litres, borewell_inflow_litres, tanker_inflow_litres, rainwater_inflow_litres, total_inflow_litres, consumption_litres, known_outflow_litres, measured_overflow_litres, confirmed_loss_litres, closing_storage_litres, unexplained_diff_litres, status, data_completeness, uncertainty_litres, is_simulated, computed_at)
				 VALUES ($1,$2,NULLIF($3,'')::uuid,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13,$14,$15,$16,$17,$18,$19,$20,$21,$22,$23) ON CONFLICT (id) DO NOTHING`,
				acc.ID, acc.BuildingID, acc.OrganisationID, string(acc.PeriodType), acc.PeriodStart, acc.PeriodEnd, acc.OpeningStorageLitres, acc.MunicipalInflowLitres, acc.BorewellInflowLitres, acc.TankerInflowLitres, acc.RainwaterInflowLitres, acc.TotalInflowLitres, acc.ConsumptionLitres, acc.KnownOutflowLitres, acc.MeasuredOverflowLitres, acc.ConfirmedLossLitres, acc.ClosingStorageLitres, acc.UnexplainedDiffLitres, string(acc.Status), acc.DataCompleteness, acc.UncertaintyLitres, acc.IsSimulated, acc.ComputedAt)
		}

		wardID := fmt.Sprintf("ward-%d", (i%6)+1)
		_, _ = h.computeBuildingWISLocked(bID, wardID, i%7 == 0)

		part := bank.Participant{
			ID: newUUID(), BuildingID: bID, OrganisationID: orgID, WardID: wardID,
			ParticipantType: string(b.Category), AllowSurplusSharing: i%2 == 1,
			AllowTankerReceiving: true, EssentialReserveL: 3000, SafetyMarginL: 1000,
			Status: "ACTIVE", EnrolledAt: now,
		}
		h.Store.bankParts[bID] = part
		if h.Store.DB != nil {
			_, _ = h.Store.DB.ExecContext(r.Context(),
				`INSERT INTO bank_participants (id, building_id, organisation_id, ward_id, participant_type, allow_surplus_sharing, allow_tanker_receiving, essential_reserve_litres, safety_margin_litres, status, enrolled_at)
				 VALUES ($1,$2,NULLIF($3,'')::uuid,$4,$5,$6,$7,$8,$9,$10,$11) ON CONFLICT (building_id) DO NOTHING`,
				part.ID, part.BuildingID, part.OrganisationID, part.WardID, part.ParticipantType, part.AllowSurplusSharing, part.AllowTankerReceiving, part.EssentialReserveL, part.SafetyMarginL, part.Status, part.EnrolledAt)
		}

		elig := bank.DiscoverEligibleSurplus(part, closeL, consL, 1.0)
		if elig >= 1000 {
			so := bank.SurplusOffer{
				ID: newUUID(), BuildingID: bID, WardID: wardID,
				EligibleSurplusLitres: elig, WaterQualityStatus: "NON_POTABLE_RWH",
				EvidenceRef: "seed:" + extID, Status: "OPEN", CreatedAt: now,
			}
			h.Store.surplusOffers = append(h.Store.surplusOffers, so)
			if h.Store.DB != nil {
				_, _ = h.Store.DB.ExecContext(r.Context(),
					`INSERT INTO surplus_offers (id, building_id, ward_id, eligible_surplus_litres, water_quality_status, evidence_ref, status, created_at)
					 VALUES ($1,$2,$3,$4,$5,$6,$7,$8) ON CONFLICT (id) DO NOTHING`,
					so.ID, so.BuildingID, so.WardID, so.EligibleSurplusLitres, so.WaterQualityStatus, so.EvidenceRef, so.Status, so.CreatedAt)
			}
			surplusCount++

			_, _ = h.Store.creditLedger.Issue(newUUID(), credits.IssueRequest{
				BuildingID: bID, OrganisationID: orgID, WardID: wardID,
				QuantityKL: elig / 1000.0, EvidenceRef: "seed-credit:" + extID,
				VerificationState: "ACCEPT", MeasurementBoundary: "building_inlet",
				WaterQualityOK: true, Actor: "demo-seed", IsSimulated: true,
			}, now)
		} else if i%3 == 0 {
			dr := bank.DemandRequest{
				ID: newUUID(), BuildingID: bID, WardID: wardID,
				RequestedLitres: 3500, RequiredQuality: "NON_POTABLE_RWH",
				Priority: (i % 3) + 1, Status: "OPEN", CreatedAt: now,
			}
			h.Store.demandReqs = append(h.Store.demandReqs, dr)
			if h.Store.DB != nil {
				_, _ = h.Store.DB.ExecContext(r.Context(),
					`INSERT INTO water_demand_requests (id, building_id, ward_id, requested_litres, required_quality, priority, status, created_at)
					 VALUES ($1,$2,$3,$4,$5,$6,$7,$8) ON CONFLICT (id) DO NOTHING`,
					dr.ID, dr.BuildingID, dr.WardID, dr.RequestedLitres, dr.RequiredQuality, dr.Priority, dr.Status, dr.CreatedAt)
			}
			demandCount++
		}
	}

	writeJSON(w, http.StatusCreated, map[string]any{
		"seeded_buildings":  createdBuildings,
		"total_buildings":   len(h.Store.buildings),
		"surplus_offers":    surplusCount,
		"demand_requests":   demandCount,
		"bank_participants": len(h.Store.bankParts),
		"simulated":         true,
		"note":              "Demonstrative 100-building Hyderabad dataset with sources, calibrated tanks, reconciled accounts, WIS, Rainwater Bank offers, and water credits.",
	})
}
