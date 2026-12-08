package metrics

import (
	"testing"
	"time"
)

func fptr(v float64) *float64 { return &v }

func TestMetricsNeverSilentlySubstituteZero(t *testing.T) {
	now := time.Now().UTC()
	res := ComputeBuildingMetrics(BuildingMetricInput{
		BuildingID:       "b1",
		ConsumptionLitres: fptr(4000),
		DataCompleteness: 0.5,
	}, now)

	byID := map[string]MetricValue{}
	for _, m := range res {
		byID[m.MetricID] = m
	}
	// Missing occupancy -> per_capita_consumption_lpcd must be nil & UNAVAILABLE, never 0
	if lpcd := byID["per_capita_consumption_lpcd"]; lpcd.Value != nil || lpcd.DataClass != ClassUnavailable {
		t.Fatalf("expected nil/UNAVAILABLE for missing occupancy, got %+v", lpcd)
	}
	// Missing groundwater -> nil & UNAVAILABLE
	if gw := byID["groundwater_level_m"]; gw.Value != nil || gw.DataClass != ClassUnavailable {
		t.Fatalf("expected nil/UNAVAILABLE for missing groundwater level, got %+v", gw)
	}
}

func TestMetricsFormulasAndVerifiedFraction(t *testing.T) {
	now := time.Now().UTC()
	res := ComputeBuildingMetrics(BuildingMetricInput{
		BuildingID:           "b2",
		RainfallMM:           fptr(20),
		RoofAreaM2:           fptr(500),
		RunoffCoeff:          fptr(0.85),
		ActualRWHLitres:      fptr(6800),
		CurrentStorageLitres: fptr(12000),
		MaxCapacityLitres:    fptr(20000),
		ConsumptionLitres:    fptr(4000),
		VerifiedVolumeL:      6800,
		EscrowedVolumeL:      1200,
		AcceptedCount:        4,
		TotalCount:           5,
		DataCompleteness:     1.0,
	}, now)

	byID := map[string]MetricValue{}
	for _, m := range res {
		byID[m.MetricID] = m
	}
	// Potential = 20 * 500 * 0.85 = 8500 L; efficiency = 6800 / 8500 = 0.8
	if pot := byID["rooftop_collection_potential_l"]; pot.Value == nil || *pot.Value != 8500 {
		t.Fatalf("expected potential 8500, got %+v", pot)
	}
	if eff := byID["harvesting_efficiency"]; eff.Value == nil || *eff.Value != 0.8 {
		t.Fatalf("expected efficiency 0.8, got %+v", eff)
	}
	// Verified fraction = 6800 / (6800 + 1200) = 0.85 (never hardcoded 1.0!)
	if vf := byID["verified_water_fraction"]; vf.Value == nil || *vf.Value != 0.85 {
		t.Fatalf("expected verified_water_fraction 0.85, got %+v", vf)
	}
}
