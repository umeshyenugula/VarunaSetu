// Package accounting implements the deterministic Building Water Accounting
// Engine and reconciliation equation: S_opening + I = S_closing + O + D.
package accounting

import (
	"math"
	"time"
)

type PeriodType string

const (
	PeriodHourly  PeriodType = "hourly"
	PeriodDaily   PeriodType = "daily"
	PeriodMonthly PeriodType = "monthly"
)

type AccountStatus string

const (
	StatusComplete             AccountStatus = "COMPLETE"
	StatusPartial              AccountStatus = "PARTIAL"
	StatusReviewRequired       AccountStatus = "REVIEW_REQUIRED"
	StatusInsufficientEvidence AccountStatus = "INSUFFICIENT_EVIDENCE"
)

type InflowItem struct {
	ID                  string
	SourceType          string // municipal | borewell | tanker | rainwater
	MeasurementBoundary string // building_inlet | internal_transfer | ...
	VolumeLitres        float64
	VerificationState   string // ACCEPT | PROVISIONAL_ESCROW | QUARANTINE
	UncertaintyLitres   float64
}

type OutflowItem struct {
	ID                  string
	ConsumptionLitres   float64
	KnownOutflowLitres  float64
	ConfirmedLossLitres float64
	MeasurementBoundary string
	VerificationState   string
}

type ReconcileInput struct {
	BuildingID             string
	OrganisationID         string
	PeriodType             PeriodType
	PeriodStart            time.Time
	PeriodEnd              time.Time
	HasOpeningStorage      bool
	OpeningStorageLitres   float64
	HasClosingStorage      bool
	ClosingStorageLitres   float64
	MeasuredOverflowLitres float64
	Inflows                []InflowItem
	Outflows               []OutflowItem
	ExpectedSourcesCount   int
	ReportingSourcesCount  int
	DiscrepancyTolFrac     float64 // default 0.08 (8%)
	DiscrepancyTolMinL     float64 // default 200 L
	IsSimulated            bool
}

type WaterAccount struct {
	ID                     string        `json:"id,omitempty"`
	BuildingID             string        `json:"building_id"`
	OrganisationID         string        `json:"organisation_id,omitempty"`
	PeriodType             PeriodType    `json:"period_type"`
	PeriodStart            time.Time     `json:"period_start"`
	PeriodEnd              time.Time     `json:"period_end"`
	OpeningStorageLitres   float64       `json:"opening_storage_litres"`
	MunicipalInflowLitres  float64       `json:"municipal_inflow_litres"`
	BorewellInflowLitres   float64       `json:"borewell_inflow_litres"`
	TankerInflowLitres     float64       `json:"tanker_inflow_litres"`
	RainwaterInflowLitres  float64       `json:"rainwater_inflow_litres"`
	TotalInflowLitres      float64       `json:"total_inflow_litres"`
	ConsumptionLitres      float64       `json:"consumption_litres"`
	KnownOutflowLitres     float64       `json:"known_outflow_litres"`
	MeasuredOverflowLitres float64       `json:"measured_overflow_litres"`
	ConfirmedLossLitres    float64       `json:"confirmed_loss_litres"`
	ClosingStorageLitres   float64       `json:"closing_storage_litres"`
	UnexplainedDiffLitres  float64       `json:"unexplained_diff_litres"`
	Status                 AccountStatus `json:"status"`
	DataCompleteness       float64       `json:"data_completeness"`
	UncertaintyLitres      float64       `json:"uncertainty_litres"`
	IsSimulated            bool          `json:"is_simulated"`
	Findings               []string      `json:"findings,omitempty"`
	ComputedAt             time.Time     `json:"computed_at"`
}

// Reconcile executes S_opening + I = S_closing + O + D using fixed-point
// 0.0001-litre integer arithmetic to prevent floating-point drift.
func Reconcile(in ReconcileInput, now time.Time) WaterAccount {
	if in.DiscrepancyTolFrac <= 0 {
		in.DiscrepancyTolFrac = 0.08
	}
	if in.DiscrepancyTolMinL <= 0 {
		in.DiscrepancyTolMinL = 200.0
	}

	var (
		openFP, closeFP, ovfFP                     int64
		muniFP, boreFP, tankFP, rainFP, totInFP    int64
		consFP, knownOutFP, confLossFP, uncertFP   int64
		provisionalCount, quarantineCount, xferCnt int
	)

	openFP = toFP(in.OpeningStorageLitres)
	closeFP = toFP(in.ClosingStorageLitres)
	ovfFP = toFP(in.MeasuredOverflowLitres)

	for _, item := range in.Inflows {
		// Prevent double counting: internal tank-to-tank transfers are never new building inflows.
		if item.MeasurementBoundary == "internal_transfer" || item.MeasurementBoundary == "transfer" {
			xferCnt++
			continue
		}
		if item.VerificationState == "QUARANTINE" {
			quarantineCount++
			continue
		}
		if item.VerificationState == "PROVISIONAL_ESCROW" {
			provisionalCount++
		}
		v := toFP(item.VolumeLitres)
		uncertFP += toFP(item.UncertaintyLitres)
		switch item.SourceType {
		case "municipal":
			muniFP += v
		case "borewell":
			boreFP += v
		case "tanker":
			tankFP += v
		case "rainwater":
			rainFP += v
		}
		totInFP += v
	}

	for _, out := range in.Outflows {
		if out.MeasurementBoundary == "internal_transfer" || out.MeasurementBoundary == "transfer" {
			continue
		}
		if out.VerificationState == "QUARANTINE" {
			quarantineCount++
			continue
		}
		consFP += toFP(out.ConsumptionLitres)
		knownOutFP += toFP(out.KnownOutflowLitres)
		confLossFP += toFP(out.ConfirmedLossLitres)
	}

	totalOutflowsFP := consFP + knownOutFP + ovfFP + confLossFP
	// S_opening + I = S_closing + O + D  =>  D = (S_opening + I) - (S_closing + O)
	diffFP := (openFP + totInFP) - (closeFP + totalOutflowsFP)

	completeness := 1.0
	if !in.HasOpeningStorage || !in.HasClosingStorage {
		completeness *= 0.4
	}
	if in.ExpectedSourcesCount > 0 {
		ratio := float64(in.ReportingSourcesCount) / float64(in.ExpectedSourcesCount)
		if ratio > 1 {
			ratio = 1
		}
		completeness *= ratio
	}
	completeness = math.Round(completeness*10000) / 10000

	var findings []string
	if xferCnt > 0 {
		findings = append(findings, "internal tank transfers excluded from building inflows to prevent double counting")
	}
	if provisionalCount > 0 {
		findings = append(findings, "period includes provisional escrow measurements pending corroboration")
	}
	if quarantineCount > 0 {
		findings = append(findings, "quarantined telemetry excluded from accepted inflows/outflows")
	}

	status := StatusComplete
	if !in.HasOpeningStorage || !in.HasClosingStorage {
		status = StatusInsufficientEvidence
		findings = append(findings, "missing opening or closing storage boundary reading")
	} else {
		totalAvailable := fromFP(openFP + totInFP)
		tol := math.Max(in.DiscrepancyTolMinL, totalAvailable*in.DiscrepancyTolFrac)
		absDiff := math.Abs(fromFP(diffFP))
		if absDiff > tol || quarantineCount > 0 {
			status = StatusReviewRequired
			if absDiff > tol {
				findings = append(findings, "unexplained accounting difference exceeds tolerance; do not assume leakage without physical inspection")
			}
		} else if provisionalCount > 0 || completeness < 0.8 {
			status = StatusPartial
		}
	}

	return WaterAccount{
		BuildingID:             in.BuildingID,
		OrganisationID:         in.OrganisationID,
		PeriodType:             in.PeriodType,
		PeriodStart:            in.PeriodStart.UTC(),
		PeriodEnd:              in.PeriodEnd.UTC(),
		OpeningStorageLitres:   fromFP(openFP),
		MunicipalInflowLitres:  fromFP(muniFP),
		BorewellInflowLitres:   fromFP(boreFP),
		TankerInflowLitres:     fromFP(tankFP),
		RainwaterInflowLitres:  fromFP(rainFP),
		TotalInflowLitres:      fromFP(totInFP),
		ConsumptionLitres:      fromFP(consFP),
		KnownOutflowLitres:     fromFP(knownOutFP),
		MeasuredOverflowLitres: fromFP(ovfFP),
		ConfirmedLossLitres:    fromFP(confLossFP),
		ClosingStorageLitres:   fromFP(closeFP),
		UnexplainedDiffLitres:  fromFP(diffFP),
		Status:                 status,
		DataCompleteness:       completeness,
		UncertaintyLitres:      fromFP(uncertFP),
		IsSimulated:            in.IsSimulated,
		Findings:               findings,
		ComputedAt:             now.UTC(),
	}
}

func toFP(v float64) int64 {
	if math.IsNaN(v) || math.IsInf(v, 0) {
		return 0
	}
	return int64(math.Round(v * 10000))
}

func fromFP(fp int64) float64 {
	return float64(fp) / 10000.0
}
