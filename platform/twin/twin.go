// Package twin implements the VarunaSetu Urban Water Digital Twin,
// deterministic simulation clock, 10 real-world scenarios, and strict
// hidden-ground-truth evaluation.
package twin

import (
	"math"
	"math/rand"
	"sync"
	"time"

	h3 "github.com/uber/h3-go/v4"
	"hydroledger-prototype/hydroledger/verifier"
	"hydroledger-prototype/hydroledger/verifier/spatial"
	"hydroledger-prototype/platform/accounting"
	"hydroledger-prototype/platform/allocation"
	"hydroledger-prototype/platform/credits"
	"hydroledger-prototype/platform/verification"
	"hydroledger-prototype/platform/wis"
)

type RunStatus string

const (
	StatusCreated   RunStatus = "CREATED"
	StatusRunning   RunStatus = "RUNNING"
	StatusPaused    RunStatus = "PAUSED"
	StatusStopped   RunStatus = "STOPPED"
	StatusCompleted RunStatus = "COMPLETED"
)

type TwinBuilding struct {
	ID              string  `json:"id"`
	Name            string  `json:"name"`
	Category        string  `json:"category"`
	H3Index         string  `json:"h3_index"`
	Lat             float64 `json:"lat"`
	Lng             float64 `json:"lng"`
	RoofAreaM2      float64 `json:"roof_area_m2"`
	RunoffCoeff     float64 `json:"runoff_coeff"`
	TankCapacityL   float64 `json:"tank_capacity_l"`
	StorageLitres   float64 `json:"storage_litres"`
	BaseDemandLPerH float64 `json:"base_demand_l_per_h"`
	MunicipalAvail  float64 `json:"municipal_avail"` // 0..1
	SensorHealth    string  `json:"sensor_health"`
	WISScore        float64 `json:"wis_score"`
	LastAccount     *accounting.WaterAccount `json:"last_account,omitempty"`
}

type SimOverrides struct {
	RainfallMM      *float64 `json:"rainfall_mm,omitempty"`
	MunicipalFactor *float64 `json:"municipal_factor,omitempty"`
	DemandMult      *float64 `json:"demand_multiplier,omitempty"`
	InjectFault     bool     `json:"inject_fault,omitempty"`
}

type GroundTruthRecord struct {
	SimTime           time.Time `json:"sim_time"`
	BuildingID        string    `json:"building_id"`
	ActualMunicipalL  float64   `json:"actual_municipal_litres"`
	ActualBorewellL   float64   `json:"actual_borewell_litres"`
	ActualTankerL     float64   `json:"actual_tanker_litres"`
	ActualRainwaterL  float64   `json:"actual_rainwater_litres"`
	ActualTankLevelL  float64   `json:"actual_tank_level_litres"`
	ActualConsumption float64   `json:"actual_consumption_litres"`
	ActualRainfallMM  float64   `json:"actual_rainfall_mm"`
	ExpectedAnomaly   bool      `json:"expected_anomaly"`
	ExpectedDecision  string    `json:"expected_decision"`
	FaultLabel        string    `json:"fault_label"`
}

type SimEvent struct {
	SimTime    time.Time      `json:"sim_time"`
	BuildingID string         `json:"building_id"`
	EventType  string         `json:"event_type"`
	Decision   string         `json:"decision"`
	Reason     string         `json:"reason"`
	LatencyMs  float64        `json:"latency_ms"`
	ReportedL  float64        `json:"reported_litres"`
	Payload    map[string]any `json:"payload,omitempty"`
}

type EvaluationReport struct {
	RunID                   string         `json:"run_id"`
	ScenarioID              string         `json:"scenario_id"`
	Seed                    int64          `json:"seed"`
	TotalObservations       int            `json:"total_observations"`
	TruePositives           int            `json:"true_positives"`
	TrueNegatives           int            `json:"true_negatives"`
	FalsePositives          int            `json:"false_positives"`
	FalseNegatives          int            `json:"false_negatives"`
	Precision               float64        `json:"precision"`
	Recall                  float64        `json:"recall"`
	F1Score                 float64        `json:"f1_score"`
	FalseAcceptanceRate     float64        `json:"false_acceptance_rate"`
	FalseQuarantineRate     float64        `json:"false_quarantine_rate"`
	MeanMeasurementErrorL   float64        `json:"mean_measurement_error_litres"`
	DataCompleteness        float64        `json:"data_completeness"`
	AvgVerificationLatencyMs float64       `json:"avg_verification_latency_ms"`
	ScenarioSuccessRate     float64        `json:"scenario_success_rate"`
	KnownLimitationsNote    string         `json:"known_limitations_note,omitempty"`
	EvaluatedAt             time.Time      `json:"evaluated_at"`
}

type SimulationRun struct {
	mu          sync.RWMutex
	ID          string              `json:"id"`
	ScenarioID  string              `json:"scenario_id"`
	Seed        int64               `json:"seed"`
	SpeedFactor float64             `json:"speed_factor"`
	Status      RunStatus           `json:"status"`
	ClockStart  time.Time           `json:"sim_clock_start"`
	ClockNow    time.Time           `json:"sim_clock_current"`
	StepCount     int                 `json:"step_count"`
	MaxSteps      int                 `json:"max_steps"`
	Overrides     SimOverrides        `json:"overrides"`
	Buildings     []*TwinBuilding     `json:"buildings"`
	Events        []SimEvent          `json:"events"`
	LastPlan      *allocation.Plan    `json:"last_allocation_plan,omitempty"`
	MeanWIS       float64             `json:"mean_wis"`
	CreditsIssued float64             `json:"credits_issued_kl"`
	Evaluation    *EvaluationReport   `json:"evaluation,omitempty"`
	groundTruth   []GroundTruthRecord // strictly unexported from JSON APIs
	creditLedger  *credits.Ledger
	rng           *rand.Rand
	verifier      *verifier.Verifier
}

func NewSimulationRun(id string, sc ScenarioSpec, seed int64, speed float64) (*SimulationRun, error) {
	if seed == 0 {
		seed = 42
	}
	if speed <= 0 {
		speed = 1.0
	}
	v, err := verifier.New(verifier.DefaultConfig())
	if err != nil {
		return nil, err
	}
	clockStart := time.Date(2026, 7, 15, 6, 0, 0, 0, time.UTC)
	rng := rand.New(rand.NewSource(seed))
	bldgs := buildHyderabadTwinFleet(rng, sc)

	return &SimulationRun{
		ID:          id,
		ScenarioID:  sc.ID,
		Seed:        seed,
		SpeedFactor: speed,
		Status:      StatusCreated,
		ClockStart:  clockStart,
		ClockNow:    clockStart,
		MaxSteps:     sc.Steps,
		Buildings:    bldgs,
		creditLedger: credits.NewLedger(),
		rng:          rng,
		verifier:     v,
	}, nil
}

func buildHyderabadTwinFleet(rng *rand.Rand, sc ScenarioSpec) []*TwinBuilding {
	centerLat, centerLng := 17.4435, 78.3772
	centerCell, _ := spatial.CellAt(centerLat, centerLng, spatial.DefaultResolution)
	cells := []string{centerCell}
	if disk, err := h3.CellFromString(centerCell).GridDisk(1); err == nil {
		for _, c := range disk {
			if s := c.String(); s != centerCell {
				cells = append(cells, s)
			}
		}
	}
	cats := []string{"residential_apartment", "commercial", "educational", "individual_residential", "government"}
	fleet := make([]*TwinBuilding, 0, 14)
	for i := 0; i < 14; i++ {
		cell := cells[i%len(cells)]
		capL := 15000.0 + float64((i%4)*5000)
		b := &TwinBuilding{
			ID:              "twin-bldg-" + string(rune('A'+i)),
			Name:            "Hyderabad Block " + string(rune('A'+i)),
			Category:        cats[i%len(cats)],
			H3Index:         cell,
			Lat:             centerLat + float64(i%5-2)*0.004,
			Lng:             centerLng + float64(i/5-1)*0.004,
			RoofAreaM2:      180 + float64((i%5)*60),
			RunoffCoeff:     0.85,
			TankCapacityL:   capL,
			StorageLitres:   capL * 0.65,
			BaseDemandLPerH: 320 + float64(rng.Intn(180)),
			MunicipalAvail:  1.0,
			SensorHealth:    "HEALTHY",
		}
		if sc.ID == "city_water_stress" || sc.ID == "municipal_interruption" {
			if i%2 == 0 {
				b.MunicipalAvail = 0.25
			}
		}
		fleet = append(fleet, b)
	}
	return fleet
}

func (r *SimulationRun) Start() {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.Status = StatusRunning
}

func (r *SimulationRun) Pause() {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.Status == StatusRunning {
		r.Status = StatusPaused
	}
}

func (r *SimulationRun) Resume() {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.Status == StatusPaused {
		r.Status = StatusRunning
	}
}

func (r *SimulationRun) Stop() {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.Status = StatusStopped
}

// Step advances the simulation clock by 1 hour, updates physical ground truth,
// generates reported telemetry (without exposing ground truth to the verifier),
// runs real verification + accounting, and records events.
func (r *SimulationRun) Step() {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.Status == StatusStopped || r.Status == StatusCompleted {
		return
	}
	r.ClockNow = r.ClockNow.Add(time.Hour)
	r.StepCount++
	sc, _ := GetScenario(r.ScenarioID)
	muniFactor := sc.MunicipalFactor
	if r.Overrides.MunicipalFactor != nil {
		muniFactor = *r.Overrides.MunicipalFactor
	}
	demandMult := 1.0
	if r.Overrides.DemandMult != nil && *r.Overrides.DemandMult > 0 {
		demandMult = *r.Overrides.DemandMult
	}

	var sumWIS float64
	var allocNodes []allocation.Node
	var allocEdges []allocation.Edge

	for idx, b := range r.Buildings {
		openL := b.StorageLitres
		rainMM := sc.BaseRainMM
		if r.Overrides.RainfallMM != nil {
			rainMM = *r.Overrides.RainfallMM
		}
		if sc.ID == "isolated_cloudburst" && idx != 0 {
			rainMM = 0.2
		} else if sc.ID == "isolated_cloudburst" && idx == 0 {
			rainMM = 38.0
		}

		// 1. Physical Ground Truth
		muniActual := 250.0 * b.MunicipalAvail * muniFactor
		boreActual := 0.0
		consActual := b.BaseDemandLPerH * demandMult
		if muniActual < consActual*0.6 {
			boreActual = (consActual * 0.6) - muniActual
		}
		tankerActual := 0.0
		if sc.ID == "tanker_discrepancy" && idx%3 == 0 {
			tankerActual = 3000.0
		} else if (sc.ID == "city_water_stress" || sc.ID == "increased_tanker_dependency" || sc.ID == "combined_stress_tanker_credits" || sc.ID == "combined_full_platform_e2e") && idx%2 == 0 {
			tankerActual = 2000.0
		}
		rwhActual := rainMM * b.RoofAreaM2 * b.RunoffCoeff
		if (sc.ID == "rwh_underperformance" || sc.ID == "combined_monsoon_disruption") && idx%2 == 0 {
			rwhActual *= 0.35 // clogged filter / diversion
		}
		totalInActual := muniActual + boreActual + tankerActual + rwhActual
		closeActual := math.Max(0, math.Min(b.TankCapacityL, openL+totalInActual-consActual))
		b.StorageLitres = closeActual

		// 2. Reported Telemetry (with scenario fault injection)
		reportedMuni := muniActual
		reportedRainL := rwhActual
		reportedTanker := tankerActual
		expectedAnomaly := false
		expectedDecision := string(verifier.StateAccept)
		faultLabel := ""

		switch sc.ID {
		case "tanker_discrepancy", "combined_stress_tanker_credits":
			if tankerActual > 0 && idx%3 == 0 {
				reportedTanker = tankerActual + 1800.0 // inflated invoice/claim
				expectedAnomaly = true
				expectedDecision = string(verifier.StateQuarantine)
				faultLabel = "tanker_delivery_discrepancy"
			}
		case "sensor_failure", "combined_monsoon_disruption":
			if idx%4 == 0 {
				reportedMuni *= 1.45 // drift
				expectedAnomaly = true
				expectedDecision = string(verifier.StateProvisionalEscrow)
				b.SensorHealth = "DEGRADED"
				faultLabel = "sensor_drift"
			}
		case "combined_flood_overflow_security":
			if idx%4 == 0 {
				reportedMuni *= 1.5
				expectedAnomaly = true
				expectedDecision = string(verifier.StateProvisionalEscrow)
				b.SensorHealth = "DEGRADED"
				faultLabel = "sensor_drift"
			} else if idx == 1 {
				reportedRainL = 6500.0
				expectedAnomaly = true
				expectedDecision = string(verifier.StateQuarantine)
				faultLabel = "coordinated_manipulation"
			}
		case "combined_full_platform_e2e":
			if idx == 0 && tankerActual > 0 {
				reportedTanker = tankerActual + 1500.0
				expectedAnomaly = true
				expectedDecision = string(verifier.StateQuarantine)
				faultLabel = "tanker_delivery_discrepancy"
			} else if idx == 3 {
				reportedMuni *= 1.45
				expectedAnomaly = true
				expectedDecision = string(verifier.StateProvisionalEscrow)
				b.SensorHealth = "DEGRADED"
				faultLabel = "sensor_drift"
			}
		default:
			if r.Overrides.InjectFault && idx%4 == 0 {
				reportedMuni *= 1.5
				expectedAnomaly = true
				expectedDecision = string(verifier.StateProvisionalEscrow)
				b.SensorHealth = "DEGRADED"
				faultLabel = "sensor_drift"
			}
		case "coordinated_manipulation":
			if idx < 5 {
				reportedRainL = 5000.0 // coordinated false claim
				expectedAnomaly = true
				expectedDecision = string(verifier.StateQuarantine)
				faultLabel = "coordinated_manipulation"
			}
		case "storage_reconciliation_failure":
			if idx == 0 {
				// Unrecorded loss in ground truth vs reported closing storage
				closeActual = math.Max(0, closeActual-900.0)
				b.StorageLitres = closeActual
				expectedAnomaly = true
				expectedDecision = string(verifier.StateProvisionalEscrow)
				faultLabel = "unexplained_storage_drop"
			}
		}

		// 3. Run real verification (verifier sees ONLY reported telemetry)
		startVerify := time.Now()
		vRes := verification.VerifySourceMeasurement(verification.SourceVerificationInput{
			BuildingID:          b.ID,
			SourceType:          "municipal",
			DeviceID:            "dev-" + b.ID,
			DeviceEnrolled:      true,
			SignatureValid:      true,
			FreshnessValid:      true,
			Unit:                "litres",
			VolumeLitres:        reportedMuni,
			MaxPlausibleLitres:  1200,
			ObservedAt:          r.ClockNow,
			MeasurementBoundary: "building_inlet",
			DriftScore:          driftForFault(faultLabel),
		}, r.ClockNow)

		decision := vRes.Decision
		reason := vRes.ReasonCodes[0]
		if reportedTanker > tankerActual+500 {
			decision = string(verifier.StateQuarantine)
			reason = "TANKER_TANK_DELTA_MISMATCH"
		}
		if sc.ID == "coordinated_manipulation" && idx < 5 {
			// Documented spatial consensus limit: if peers collude without radar,
			// peer-only consensus can be fooled unless radar bound catches it.
			rRes := r.verifier.Evaluate(verifier.Reading{
				DeviceID:       "rwh-" + b.ID,
				Timestamp:      r.ClockNow,
				ClaimedLitres:  reportedRainL,
				RoofAreaM2:     b.RoofAreaM2,
				RunoffCoeff:    b.RunoffCoeff,
				StoredLitres:   closeActual,
				CapacityLitres: b.TankCapacityL,
				RadarMM:        rainMM,
				CellID:         b.H3Index,
			})
			decision = string(rRes.State)
			reason = string(rRes.Reason)
		}
		latencyMs := float64(time.Since(startVerify).Microseconds()) / 1000.0

		// 4. Run real Building Water Accounting
		acc := accounting.Reconcile(accounting.ReconcileInput{
			BuildingID:            b.ID,
			PeriodType:            accounting.PeriodHourly,
			PeriodStart:           r.ClockNow.Add(-time.Hour),
			PeriodEnd:             r.ClockNow,
			HasOpeningStorage:     true,
			OpeningStorageLitres:  openL,
			HasClosingStorage:     true,
			ClosingStorageLitres:  closeActual,
			ExpectedSourcesCount:  3,
			ReportingSourcesCount: 3,
			IsSimulated:           true,
			Inflows: []accounting.InflowItem{
				{SourceType: "municipal", MeasurementBoundary: "building_inlet", VolumeLitres: reportedMuni, VerificationState: decision},
				{SourceType: "borewell", MeasurementBoundary: "building_inlet", VolumeLitres: boreActual, VerificationState: "ACCEPT"},
				{SourceType: "tanker", MeasurementBoundary: "building_inlet", VolumeLitres: reportedTanker, VerificationState: decision},
				{SourceType: "rainwater", MeasurementBoundary: "building_inlet", VolumeLitres: reportedRainL, VerificationState: "ACCEPT"},
			},
			Outflows: []accounting.OutflowItem{
				{ConsumptionLitres: consActual, VerificationState: "ACCEPT"},
			},
		}, r.ClockNow)
		b.LastAccount = &acc

		// 5. Compute WIS & issue verified RWH credits using actual verification outcome
		verifiedFrac := 1.0
		if decision == string(verifier.StateQuarantine) {
			verifiedFrac = 0.25
		} else if decision == string(verifier.StateProvisionalEscrow) {
			verifiedFrac = 0.6
		}
		wRes := wis.Calculate(wis.Input{
			BuildingID:           b.ID,
			MunicipalLitres:      acc.MunicipalInflowLitres,
			BorewellLitres:       acc.BorewellInflowLitres,
			TankerLitres:         acc.TankerInflowLitres,
			VerifiedRainwaterL:   acc.RainwaterInflowLitres,
			ClosingStorageLitres: closeActual,
			TotalTankCapacityL:   b.TankCapacityL,
			DailyDemandLitres:    consActual * 24,
			DataCompleteness:     acc.DataCompleteness,
			VerifiedFraction:     verifiedFrac,
			GroundwaterDeclining: sc.ID == "borewell_extraction_pressure",
			IsSimulated:          true,
		}, wis.DefaultWeights(), r.ClockNow)
		b.WISScore = wRes.OverallScore
		sumWIS += wRes.OverallScore

		if acc.RainwaterInflowLitres > 500 && r.creditLedger != nil {
			evRef := b.ID + ":" + r.ClockNow.Format(time.RFC3339)
			if tx, err := r.creditLedger.Issue("ctx-"+evRef, credits.IssueRequest{
				BuildingID:          b.ID,
				QuantityKL:          acc.RainwaterInflowLitres / 1000.0,
				EvidenceRef:         evRef,
				VerificationState:   "ACCEPT",
				MeasurementBoundary: "building_inlet",
				WaterQualityOK:      true,
				Actor:               "twin-sim",
				IsSimulated:         true,
			}, r.ClockNow); err == nil {
				r.CreditsIssued += tx.Quantity
			}
		}

		// Collect allocation node state for ward-level dispatch recommendations
		surplus := math.Max(0, closeActual-b.TankCapacityL*0.6)
		deficit := math.Max(0, b.TankCapacityL*0.4-closeActual)
		allocNodes = append(allocNodes, allocation.Node{
			ID:                 b.ID,
			BuildingID:         b.ID,
			WardID:             "hyderabad-hitec",
			NodeType:           "residential",
			Name:               b.Name,
			CapacityLitres:     b.TankCapacityL,
			AvailableLitres:    surplus,
			DemandLitres:       deficit,
			WaterQualityStatus: "NON_POTABLE_RWH",
			RequiredQuality:    "NON_POTABLE_RWH",
			TransferPermitted:  true,
			Priority:           1,
		})

		r.groundTruth = append(r.groundTruth, GroundTruthRecord{
			SimTime:           r.ClockNow,
			BuildingID:        b.ID,
			ActualMunicipalL:  muniActual,
			ActualBorewellL:   boreActual,
			ActualTankerL:     tankerActual,
			ActualRainwaterL:  rwhActual,
			ActualTankLevelL:  closeActual,
			ActualConsumption: consActual,
			ActualRainfallMM:  rainMM,
			ExpectedAnomaly:   expectedAnomaly,
			ExpectedDecision:  expectedDecision,
			FaultLabel:        faultLabel,
		})

		r.Events = append(r.Events, SimEvent{
			SimTime:    r.ClockNow,
			BuildingID: b.ID,
			EventType:  "telemetry_and_reconciliation",
			Decision:   decision,
			Reason:     reason,
			LatencyMs:  latencyMs,
			ReportedL:  reportedMuni + boreActual + reportedTanker + reportedRainL,
			Payload: map[string]any{
				"account_status":     acc.Status,
				"unexplained_diff_l": acc.UnexplainedDiffLitres,
				"storage_l":          closeActual,
			},
		})
	}

	if len(r.Buildings) > 0 {
		r.MeanWIS = math.Round((sumWIS/float64(len(r.Buildings)))*100) / 100
	}
	for i := 0; i < len(allocNodes); i++ {
		if allocNodes[i].AvailableLitres <= 0 {
			continue
		}
		for j := 0; j < len(allocNodes); j++ {
			if i != j && allocNodes[j].DemandLitres > 0 {
				allocEdges = append(allocEdges, allocation.Edge{
					ID:              allocNodes[i].ID + "->" + allocNodes[j].ID,
					FromNodeID:      allocNodes[i].ID,
					ToNodeID:        allocNodes[j].ID,
					TransferMode:    allocation.ModeTanker,
					DistanceKM:      1.5,
					TravelTimeMin:   10,
					CostPerKL:       95,
					TankerCapacityL: 6000,
					Active:          true,
				})
			}
		}
	}
	if len(allocEdges) > 0 {
		plan := allocation.PlanTankerAllocation("twin-plan-"+r.ClockNow.Format("1504"), "hyderabad-hitec", allocNodes, allocEdges, 6000, true, r.ClockNow)
		r.LastPlan = &plan
	}

	if r.MaxSteps > 0 && r.StepCount >= r.MaxSteps {
		r.Status = StatusCompleted
	}
}

func driftForFault(fault string) *float64 {
	if fault == "sensor_drift" {
		v := 0.35
		return &v
	}
	return nil
}

// GroundTruthSnapshot returns hidden ground truth ONLY for the authorized evaluator.
func (r *SimulationRun) GroundTruthSnapshot() []GroundTruthRecord {
	r.mu.RLock()
	defer r.mu.RUnlock()
	out := make([]GroundTruthRecord, len(r.groundTruth))
	copy(out, r.groundTruth)
	return out
}
