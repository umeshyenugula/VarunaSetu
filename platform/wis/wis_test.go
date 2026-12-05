package wis

import (
	"testing"
	"time"
)

func TestWISCalculationAndGating(t *testing.T) {
	now := time.Now().UTC()

	// Insufficient data must not emit a confident score
	insuff := Calculate(Input{
		BuildingID:       "b1",
		DataCompleteness: 0.2,
	}, DefaultWeights(), now)
	if insuff.Status != StatusInsufficientData || insuff.OverallScore != 0 {
		t.Fatalf("expected INSUFFICIENT_DATA with 0 score, got %+v", insuff)
	}

	// High rainwater & high storage vs high groundwater reliance
	rwhResilient := Calculate(Input{
		BuildingID:           "b2",
		VerifiedRainwaterL:   4000,
		MunicipalLitres:      2000,
		ClosingStorageLitres: 20000,
		DailyDemandLitres:    4000,
		DataCompleteness:     1.0,
		VerifiedFraction:     1.0,
	}, DefaultWeights(), now)

	gwHeavy := Calculate(Input{
		BuildingID:           "b3",
		BorewellLitres:       5500,
		MunicipalLitres:      500,
		ClosingStorageLitres: 4000,
		DailyDemandLitres:    4000,
		GroundwaterDeclining: true,
		DataCompleteness:     1.0,
		VerifiedFraction:     1.0,
	}, DefaultWeights(), now)

	if rwhResilient.Status != StatusComplete || rwhResilient.OverallScore <= gwHeavy.OverallScore {
		t.Fatalf("expected RWH resilient building (%.2f) > GW heavy (%.2f)", rwhResilient.OverallScore, gwHeavy.OverallScore)
	}
	if len(rwhResilient.Components) != 7 {
		t.Fatalf("expected 7 WIS components, got %d", len(rwhResilient.Components))
	}
}
