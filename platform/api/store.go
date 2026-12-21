package api

import (
	"crypto/rand"
	"database/sql"
	"encoding/hex"
	"fmt"
	"sync"
	"time"

	"hydroledger-prototype/ledger"
	"hydroledger-prototype/platform/accounting"
	"hydroledger-prototype/platform/allocation"
	"hydroledger-prototype/platform/auth"
	"hydroledger-prototype/platform/bank"
	"hydroledger-prototype/platform/buildings"
	"hydroledger-prototype/platform/credits"
	"hydroledger-prototype/platform/quality"
	"hydroledger-prototype/platform/rainfall"
	"hydroledger-prototype/platform/reputation"
	"hydroledger-prototype/platform/sensors"
	"hydroledger-prototype/platform/sources"
	"hydroledger-prototype/platform/tanks"
	"hydroledger-prototype/platform/twin"
	"hydroledger-prototype/platform/verification"
	"hydroledger-prototype/platform/wis"
	"hydroledger-prototype/platform/witness"
)

type Store struct {
	mu              sync.RWMutex
	DB              *sql.DB
	orgs            map[string]auth.Organisation
	memberships     map[string]auth.Membership
	apiKeys         map[string]auth.Membership
	buildings       map[string]buildings.Building
	sources         map[string]sources.WaterSource
	meters          map[string]sources.Meter
	calibrations    map[string][]sources.MeterCalibration
	measurements    []sources.SourceMeasurement
	deliveries      []sources.TankerDelivery
	tanks           map[string]tanks.Tank
	tankLevels      []tanks.LevelReading
	consumption     []ConsumptionRecord
	accounts        []accounting.WaterAccount
	evidence        []verification.EvidenceRecord
	devices         map[string]sensors.DeviceRecord
	health          map[string]sensors.DeviceHealth
	maintenance     []sensors.MaintenanceRecord
	simRuns         map[string]*twin.SimulationRun
	evaluations     map[string]twin.EvaluationReport
	activeRunID     string
	wisScores       map[string][]wis.ScoreResult
	wisWeights      wis.Weights
	allocNodes      map[string]allocation.Node
	allocEdges      []allocation.Edge
	allocPlans      map[string]allocation.Plan
	creditLedger    *credits.Ledger
	bankParts       map[string]bank.Participant
	surplusOffers   []bank.SurplusOffer
	demandReqs      []bank.DemandRequest
	transfers       []bank.TransferConfirmation
	rainSvc         *rainfall.Service
	repReg          *reputation.Registry
	qualityReadings []quality.QualityReading
	auditLedger     *ledger.Ledger
	kmsSigner       witness.KMSSigner
	witness         witness.Witness
	mlForecasts     []MLForecast
	mlAnomalies     []MLAnomaly
}

type ConsumptionRecord struct {
	ID                  string    `json:"id"`
	BuildingID          string    `json:"building_id"`
	OrganisationID      string    `json:"organisation_id,omitempty"`
	MeterID             string    `json:"meter_id,omitempty"`
	VolumeLitres        float64   `json:"volume_litres"`
	KnownOutflowLitres  float64   `json:"known_outflow_litres"`
	ConfirmedLossLitres float64   `json:"confirmed_loss_litres"`
	ReadingTime         time.Time `json:"reading_time"`
	MeasurementBoundary string    `json:"measurement_boundary"`
	VerificationState   string    `json:"verification_state"`
	IsSimulated         bool      `json:"is_simulated"`
	CreatedAt           time.Time `json:"created_at"`
}

func NewStore(db *sql.DB) *Store {
	signer, _ := witness.NewLocalDevSigner("local-dev-ed25519")
	s := &Store{
		DB:           db,
		orgs:         make(map[string]auth.Organisation),
		memberships:  make(map[string]auth.Membership),
		apiKeys:      make(map[string]auth.Membership),
		buildings:    make(map[string]buildings.Building),
		sources:      make(map[string]sources.WaterSource),
		meters:       make(map[string]sources.Meter),
		calibrations: make(map[string][]sources.MeterCalibration),
		tanks:        make(map[string]tanks.Tank),
		devices:      make(map[string]sensors.DeviceRecord),
		health:       make(map[string]sensors.DeviceHealth),
		simRuns:      make(map[string]*twin.SimulationRun),
		evaluations:  make(map[string]twin.EvaluationReport),
		wisScores:    make(map[string][]wis.ScoreResult),
		wisWeights:   wis.DefaultWeights(),
		allocNodes:   make(map[string]allocation.Node),
		allocPlans:   make(map[string]allocation.Plan),
		creditLedger: credits.NewLedger(),
		bankParts:    make(map[string]bank.Participant),
		rainSvc:      rainfall.NewService(30 * time.Minute),
		repReg:       reputation.NewRegistry(),
		auditLedger:  ledger.New(),
		kmsSigner:    signer,
		witness:      witness.NewLocalDevWitness(),
	}
	if db != nil {
		s.loadFromDB()
	}
	return s
}

func (s *Store) loadFromDB() {
	if rows, err := s.DB.Query(`SELECT id, name, slug, created_at, updated_at FROM organisations`); err == nil {
		defer rows.Close()
		for rows.Next() {
			var o auth.Organisation
			if rows.Scan(&o.ID, &o.Name, &o.Slug, &o.CreatedAt, &o.UpdatedAt) == nil {
				s.orgs[o.ID] = o
			}
		}
	}
	if rows, err := s.DB.Query(`SELECT id, external_id, COALESCE(organisation_id::text,''), name, category, address, h3_index, COALESCE(roof_area_m2,0), roof_surface_type, COALESCE(runoff_coeff,0.85), capacity_litres, units_count, occupancy_count, created_at, updated_at FROM building WHERE archived_at IS NULL`); err == nil {
		defer rows.Close()
		for rows.Next() {
			var b buildings.Building
			var cat string
			if rows.Scan(&b.ID, &b.ExternalID, &b.OrganisationID, &b.Name, &cat, &b.Address, &b.H3Index, &b.RoofAreaM2, &b.RoofSurfaceType, &b.RunoffCoeff, &b.CapacityLitres, &b.UnitsCount, &b.OccupancyCount, &b.CreatedAt, &b.UpdatedAt) == nil {
				b.Category = buildings.Category(cat)
				s.buildings[b.ID] = b
			}
		}
	}
	if rows, err := s.DB.Query(`SELECT id, building_id, COALESCE(organisation_id::text,''), source_type, name, measurement_boundary, active, created_at, updated_at FROM water_sources WHERE archived_at IS NULL`); err == nil {
		defer rows.Close()
		for rows.Next() {
			var ws sources.WaterSource
			var st string
			if rows.Scan(&ws.ID, &ws.BuildingID, &ws.OrganisationID, &st, &ws.Name, &ws.MeasurementBoundary, &ws.Active, &ws.CreatedAt, &ws.UpdatedAt) == nil {
				ws.SourceType = sources.SourceType(st)
				s.sources[ws.ID] = ws
			}
		}
	}
	if rows, err := s.DB.Query(`SELECT id, building_id, COALESCE(organisation_id::text,''), name, category, geometry_type, capacity_litres::float8, length_m, width_m, height_m, radius_m, active, created_at, updated_at FROM tanks WHERE archived_at IS NULL`); err == nil {
		defer rows.Close()
		for rows.Next() {
			var tk tanks.Tank
			var cat, geom string
			if rows.Scan(&tk.ID, &tk.BuildingID, &tk.OrganisationID, &tk.Name, &cat, &geom, &tk.CapacityLitres, &tk.LengthM, &tk.WidthM, &tk.HeightM, &tk.RadiusM, &tk.Active, &tk.CreatedAt, &tk.UpdatedAt) == nil {
				tk.Category = tanks.Category(cat)
				tk.GeometryType = tanks.GeometryType(geom)
				s.tanks[tk.ID] = tk
			}
		}
	}
	compByScore := make(map[string][]wis.ComponentScore)
	if rows, err := s.DB.Query(`SELECT score_id, component_key, raw_value::float8, normalized_score::float8, weight::float8, weighted_contribution::float8, notes FROM water_independence_components`); err == nil {
		defer rows.Close()
		for rows.Next() {
			var scoreID string
			var c wis.ComponentScore
			if rows.Scan(&scoreID, &c.Key, &c.RawValue, &c.NormalizedScore, &c.Weight, &c.WeightedContribution, &c.Notes) == nil {
				c.Label = c.Key
				compByScore[scoreID] = append(compByScore[scoreID], c)
			}
		}
	}
	if rows, err := s.DB.Query(`SELECT id, building_id, COALESCE(organisation_id::text,''), ward_id, model_version, overall_score::float8, status, confidence_level::float8, data_completeness::float8, storage_resilience_days::float8, groundwater_dependency_ratio::float8, is_simulated, computed_at FROM water_independence_scores ORDER BY computed_at ASC`); err == nil {
		defer rows.Close()
		for rows.Next() {
			var w wis.ScoreResult
			if rows.Scan(&w.ID, &w.BuildingID, &w.OrganisationID, &w.WardID, &w.ModelVersion, &w.OverallScore, &w.Status, &w.ConfidenceLevel, &w.DataCompleteness, &w.StorageResilienceDays, &w.GroundwaterDependencyRatio, &w.IsSimulated, &w.ComputedAt) == nil {
				w.Components = compByScore[w.ID]
				s.wisScores[w.BuildingID] = append(s.wisScores[w.BuildingID], w)
			}
		}
	}
	if rows, err := s.DB.Query(`SELECT id, building_id, COALESCE(organisation_id::text,''), period_type, period_start, period_end, opening_storage_litres::float8, municipal_inflow_litres::float8, borewell_inflow_litres::float8, tanker_inflow_litres::float8, rainwater_inflow_litres::float8, total_inflow_litres::float8, consumption_litres::float8, known_outflow_litres::float8, measured_overflow_litres::float8, confirmed_loss_litres::float8, closing_storage_litres::float8, unexplained_diff_litres::float8, status, data_completeness::float8, uncertainty_litres::float8, is_simulated, computed_at FROM water_accounts ORDER BY computed_at ASC`); err == nil {
		defer rows.Close()
		for rows.Next() {
			var a accounting.WaterAccount
			var pt, st string
			if rows.Scan(&a.ID, &a.BuildingID, &a.OrganisationID, &pt, &a.PeriodStart, &a.PeriodEnd, &a.OpeningStorageLitres, &a.MunicipalInflowLitres, &a.BorewellInflowLitres, &a.TankerInflowLitres, &a.RainwaterInflowLitres, &a.TotalInflowLitres, &a.ConsumptionLitres, &a.KnownOutflowLitres, &a.MeasuredOverflowLitres, &a.ConfirmedLossLitres, &a.ClosingStorageLitres, &a.UnexplainedDiffLitres, &st, &a.DataCompleteness, &a.UncertaintyLitres, &a.IsSimulated, &a.ComputedAt) == nil {
				a.PeriodType = accounting.PeriodType(pt)
				a.Status = accounting.AccountStatus(st)
				s.accounts = append(s.accounts, a)
			}
		}
	}
	if rows, err := s.DB.Query(`SELECT id, building_id, COALESCE(organisation_id::text,''), ward_id, participant_type, allow_surplus_sharing, allow_tanker_receiving, essential_reserve_litres::float8, safety_margin_litres::float8, status, enrolled_at FROM bank_participants`); err == nil {
		defer rows.Close()
		for rows.Next() {
			var bp bank.Participant
			if rows.Scan(&bp.ID, &bp.BuildingID, &bp.OrganisationID, &bp.WardID, &bp.ParticipantType, &bp.AllowSurplusSharing, &bp.AllowTankerReceiving, &bp.EssentialReserveL, &bp.SafetyMarginL, &bp.Status, &bp.EnrolledAt) == nil {
				s.bankParts[bp.BuildingID] = bp
			}
		}
	}
	if rows, err := s.DB.Query(`SELECT id, building_id, ward_id, eligible_surplus_litres::float8, water_quality_status, evidence_ref, status, created_at FROM surplus_offers ORDER BY created_at ASC`); err == nil {
		defer rows.Close()
		for rows.Next() {
			var so bank.SurplusOffer
			if rows.Scan(&so.ID, &so.BuildingID, &so.WardID, &so.EligibleSurplusLitres, &so.WaterQualityStatus, &so.EvidenceRef, &so.Status, &so.CreatedAt) == nil {
				s.surplusOffers = append(s.surplusOffers, so)
			}
		}
	}
	if rows, err := s.DB.Query(`SELECT id, building_id, ward_id, requested_litres::float8, required_quality, priority, status, created_at FROM water_demand_requests ORDER BY created_at ASC`); err == nil {
		defer rows.Close()
		for rows.Next() {
			var dr bank.DemandRequest
			if rows.Scan(&dr.ID, &dr.BuildingID, &dr.WardID, &dr.RequestedLitres, &dr.RequiredQuality, &dr.Priority, &dr.Status, &dr.CreatedAt) == nil {
				s.demandReqs = append(s.demandReqs, dr)
			}
		}
	}
}

func newUUID() string {
	var b [16]byte
	_, _ = rand.Read(b[:])
	b[6] = (b[6] & 0x0f) | 0x40
	b[8] = (b[8] & 0x3f) | 0x80
	return fmt.Sprintf("%s-%s-%s-%s-%s",
		hex.EncodeToString(b[0:4]),
		hex.EncodeToString(b[4:6]),
		hex.EncodeToString(b[6:8]),
		hex.EncodeToString(b[8:10]),
		hex.EncodeToString(b[10:16]),
	)
}
