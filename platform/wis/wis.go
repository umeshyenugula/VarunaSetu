// Package wis implements the versioned, explainable Water Independence and
// Resilience Score (WIS) for buildings and wards.
package wis

import (
	"math"
	"time"
)

type Status string

const (
	StatusComplete         Status = "COMPLETE"
	StatusPartial          Status = "PARTIAL"
	StatusInsufficientData Status = "INSUFFICIENT_DATA"
)

type Weights struct {
	ModelVersion              string  `json:"model_version"`
	RainwaterContribution     float64 `json:"rainwater_contribution"`
	StorageResilience         float64 `json:"storage_resilience"`
	SourceDiversity           float64 `json:"source_diversity"`
	ExternalSupplyDependency  float64 `json:"external_supply_dependency"`
	GroundwaterSustainability float64 `json:"groundwater_sustainability"`
	DemandResilience          float64 `json:"demand_resilience"`
	MeasurementConfidence     float64 `json:"measurement_confidence"`
}

func DefaultWeights() Weights {
	return Weights{
		ModelVersion:              "wis-v1.0",
		RainwaterContribution:     0.22,
		StorageResilience:         0.20,
		SourceDiversity:           0.12,
		ExternalSupplyDependency:  0.16,
		GroundwaterSustainability: 0.12,
		DemandResilience:          0.08,
		MeasurementConfidence:     0.10,
	}
}

type Input struct {
	BuildingID             string
	OrganisationID         string
	WardID                 string
	MunicipalLitres        float64
	BorewellLitres         float64
	TankerLitres           float64
	VerifiedRainwaterL     float64
	ClosingStorageLitres   float64
	TotalTankCapacityL     float64
	DailyDemandLitres      float64
	OccupancyCount         *int
	DataCompleteness       float64 // 0..1
	VerifiedFraction       float64 // 0..1
	GroundwaterDeclining   bool
	RainfallMM             float64
	IsSimulated            bool
}

type ComponentScore struct {
	Key                  string  `json:"component_key"`
	Label                string  `json:"label"`
	RawValue             float64 `json:"raw_value"`
	NormalizedScore      float64 `json:"normalized_score"`
	Weight               float64 `json:"weight"`
	WeightedContribution float64 `json:"weighted_contribution"`
	Notes                string  `json:"notes"`
}

type ScoreResult struct {
	ID                         string             `json:"id"`
	BuildingID                 string             `json:"building_id"`
	OrganisationID             string             `json:"organisation_id,omitempty"`
	WardID                     string             `json:"ward_id,omitempty"`
	ModelVersion               string             `json:"model_version"`
	OverallScore               float64            `json:"overall_score"`
	Status                     Status             `json:"status"`
	ConfidenceLevel            float64            `json:"confidence_level"`
	DataCompleteness           float64            `json:"data_completeness"`
	VerifiedRainwaterLitres    float64            `json:"verified_rainwater_litres"`
	StorageResilienceDays      float64            `json:"storage_resilience_days"`
	GroundwaterDependencyRatio float64            `json:"groundwater_dependency_ratio"`
	SourceBreakdown            map[string]float64 `json:"source_breakdown"`
	Components                 []ComponentScore   `json:"components"`
	Vulnerabilities            []string           `json:"vulnerabilities"`
	Interventions              []string           `json:"interventions"`
	IsSimulated                bool               `json:"is_simulated"`
	ComputedAt                 time.Time          `json:"computed_at"`
}

type WardSummary struct {
	WardID              string  `json:"ward_id"`
	BuildingCount       int     `json:"building_count"`
	CompleteCount       int     `json:"complete_count"`
	MeanWIS             float64 `json:"mean_wis"`
	MeanStorageDays     float64 `json:"mean_storage_resilience_days"`
	MeanDataCompleteness float64 `json:"mean_data_completeness"`
}

func Calculate(in Input, w Weights, now time.Time) ScoreResult {
	if w.ModelVersion == "" {
		w = DefaultWeights()
	}
	totalInflow := in.MunicipalLitres + in.BorewellLitres + in.TankerLitres + in.VerifiedRainwaterL

	// Status & confidence gating: never emit a confident score without essential evidence.
	status := StatusComplete
	if in.DataCompleteness < 0.4 || (totalInflow <= 0 && in.ClosingStorageLitres <= 0) {
		status = StatusInsufficientData
	} else if in.DataCompleteness < 0.8 {
		status = StatusPartial
	}

	confidence := clamp01(in.DataCompleteness * (0.5 + 0.5*clamp01(in.VerifiedFraction)))

	// 1. Verified Rainwater Contribution (50%+ share = 100)
	rwhShare := safeDiv(in.VerifiedRainwaterL, totalInflow)
	rwhScore := math.Min(100, (rwhShare/0.50)*100.0)

	// 2. Storage Resilience (days of closing storage / daily demand; 5+ days = 100)
	demand := in.DailyDemandLitres
	if demand <= 0 && totalInflow > 0 {
		demand = totalInflow
	}
	storageDays := safeDiv(in.ClosingStorageLitres, demand)
	storageScore := math.Min(100, (storageDays/5.0)*100.0)

	// 3. Source Diversity
	activeSources := 0
	for _, v := range []float64{in.MunicipalLitres, in.BorewellLitres, in.TankerLitres, in.VerifiedRainwaterL} {
		if v > 0 {
			activeSources++
		}
	}
	diversityScore := 0.0
	switch activeSources {
	case 1:
		diversityScore = 25
	case 2:
		diversityScore = 55
	case 3:
		diversityScore = 80
	case 4:
		diversityScore = 100
	}

	// 4. External Supply Dependency (municipal + tanker share; lower is better)
	extShare := safeDiv(in.MunicipalLitres+in.TankerLitres, totalInflow)
	extScore := (1.0 - clamp01(extShare)) * 100.0

	// 5. Groundwater Sustainability (heavy borewell extraction lowers score; never boosts score)
	gwShare := safeDiv(in.BorewellLitres, totalInflow)
	gwScore := (1.0 - clamp01(gwShare)) * 100.0
	if in.GroundwaterDeclining {
		gwScore *= 0.7
	}

	// 6. Demand Resilience (135 LPCD benchmark if occupancy known, else storage buffer vs capacity)
	demandScore := 65.0
	if in.OccupancyCount != nil && *in.OccupancyCount > 0 && demand > 0 {
		lpcd := demand / float64(*in.OccupancyCount)
		if lpcd <= 135 {
			demandScore = 100
		} else {
			demandScore = math.Max(20, 100.0-(lpcd-135.0)*0.5)
		}
	} else if in.TotalTankCapacityL > 0 {
		demandScore = math.Min(100, (in.ClosingStorageLitres/in.TotalTankCapacityL)*100.0)
	}

	// 7. Measurement Confidence
	measScore := confidence * 100.0

	components := []ComponentScore{
		makeComp("rainwater_contribution", "Verified Rainwater Contribution", rwhShare*100, rwhScore, w.RainwaterContribution, "Share of verified rainwater in total inflows (50%+ = 100)"),
		makeComp("storage_resilience", "Storage Resilience", storageDays, storageScore, w.StorageResilience, "Estimated days of closing storage at current demand (5+ days = 100)"),
		makeComp("source_diversity", "Source Diversity", float64(activeSources), diversityScore, w.SourceDiversity, "Count of active independent water sources"),
		makeComp("external_supply_dependency", "External Supply Independence", extShare*100, extScore, w.ExternalSupplyDependency, "Inverse of municipal + tanker dependency"),
		makeComp("groundwater_sustainability", "Groundwater Sustainability", gwShare*100, gwScore, w.GroundwaterSustainability, "Penalizes high borewell reliance and declining aquifer trends"),
		makeComp("demand_resilience", "Demand Resilience", demand, demandScore, w.DemandResilience, "Per-capita demand efficiency or storage-capacity buffer"),
		makeComp("measurement_confidence", "Measurement Confidence", confidence*100, measScore, w.MeasurementConfidence, "Telemetry completeness and verification confidence"),
	}

	var overall float64
	var sumW float64
	for _, c := range components {
		overall += c.WeightedContribution
		sumW += c.Weight
	}
	if sumW > 0 {
		overall = overall / sumW
	}
	if status == StatusInsufficientData {
		overall = 0
	}

	var vulns, interv []string
	if status == StatusInsufficientData {
		vulns = append(vulns, "Insufficient verified telemetry or storage boundary readings to compute a reliable WIS.")
		interv = append(interv, "Ensure opening/closing tank level sensors and source meters are reporting.")
	} else {
		if extShare > 0.75 {
			vulns = append(vulns, "High external supply dependency (>75% municipal/tanker).")
			interv = append(interv, "Expand rooftop rainwater harvesting capture and storage capacity.")
		}
		if storageDays < 2.0 {
			vulns = append(vulns, "Low storage buffer (<2 days of demand).")
			interv = append(interv, "Increase underground or overhead reserve storage capacity.")
		}
		if gwShare > 0.4 {
			vulns = append(vulns, "Elevated groundwater extraction dependency (>40%).")
			interv = append(interv, "Reduce borewell pumping by prioritizing verified RWH and demand management.")
		}
		if in.DataCompleteness < 0.8 {
			vulns = append(vulns, "Partial telemetry coverage reduces score confidence.")
			interv = append(interv, "Resolve offline or uncalibrated meters.")
		}
	}

	return ScoreResult{
		BuildingID:                 in.BuildingID,
		OrganisationID:             in.OrganisationID,
		WardID:                     in.WardID,
		ModelVersion:               w.ModelVersion,
		OverallScore:               round2(overall),
		Status:                     status,
		ConfidenceLevel:            round4(confidence),
		DataCompleteness:           round4(in.DataCompleteness),
		VerifiedRainwaterLitres:    round2(in.VerifiedRainwaterL),
		StorageResilienceDays:      round2(storageDays),
		GroundwaterDependencyRatio: round4(gwShare),
		SourceBreakdown: map[string]float64{
			"municipal": round4(safeDiv(in.MunicipalLitres, totalInflow)),
			"borewell":  round4(gwShare),
			"tanker":    round4(safeDiv(in.TankerLitres, totalInflow)),
			"rainwater": round4(rwhShare),
		},
		Components:      components,
		Vulnerabilities: vulns,
		Interventions:   interv,
		IsSimulated:     in.IsSimulated,
		ComputedAt:      now.UTC(),
	}
}

func AggregateWard(wardID string, scores []ScoreResult) WardSummary {
	var sumWIS, sumDays, sumComp float64
	var complete int
	for _, s := range scores {
		if s.Status != StatusInsufficientData {
			sumWIS += s.OverallScore
			sumDays += s.StorageResilienceDays
			complete++
		}
		sumComp += s.DataCompleteness
	}
	return WardSummary{
		WardID:               wardID,
		BuildingCount:        len(scores),
		CompleteCount:        complete,
		MeanWIS:              round2(safeDiv(sumWIS, float64(complete))),
		MeanStorageDays:      round2(safeDiv(sumDays, float64(complete))),
		MeanDataCompleteness: round4(safeDiv(sumComp, float64(len(scores)))),
	}
}

func makeComp(key, label string, raw, norm, weight float64, notes string) ComponentScore {
	norm = math.Max(0, math.Min(100, norm))
	return ComponentScore{
		Key:                  key,
		Label:                label,
		RawValue:             round4(raw),
		NormalizedScore:      round2(norm),
		Weight:               weight,
		WeightedContribution: round2(norm * weight),
		Notes:                notes,
	}
}

func clamp01(v float64) float64 {
	if v < 0 {
		return 0
	}
	if v > 1 {
		return 1
	}
	return v
}

func safeDiv(a, b float64) float64 {
	if b <= 0 {
		return 0
	}
	return a / b
}

func round2(v float64) float64 { return math.Round(v*100) / 100 }
func round4(v float64) float64 { return math.Round(v*10000) / 10000 }
