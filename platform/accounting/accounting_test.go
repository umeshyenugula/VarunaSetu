package accounting

import (
	"testing"
	"time"
)

func TestReconcileExactBalanceAndTransferExclusion(t *testing.T) {
	now := time.Date(2026, 12, 5, 10, 0, 0, 0, time.UTC)
	acc := Reconcile(ReconcileInput{
		BuildingID:             "b1",
		PeriodType:             PeriodDaily,
		PeriodStart:            now.Add(-24 * time.Hour),
		PeriodEnd:              now,
		HasOpeningStorage:      true,
		OpeningStorageLitres:   5000,
		HasClosingStorage:      true,
		ClosingStorageLitres:   4000,
		MeasuredOverflowLitres: 200,
		Inflows: []InflowItem{
			{SourceType: "municipal", MeasurementBoundary: "building_inlet", VolumeLitres: 3000, VerificationState: "ACCEPT"},
			{SourceType: "rainwater", MeasurementBoundary: "building_inlet", VolumeLitres: 1000, VerificationState: "ACCEPT"},
			{SourceType: "rainwater", MeasurementBoundary: "internal_transfer", VolumeLitres: 1000, VerificationState: "ACCEPT"}, // must NOT double count
		},
		Outflows: []OutflowItem{
			{ConsumptionLitres: 4800, VerificationState: "ACCEPT"},
		},
		ExpectedSourcesCount:  2,
		ReportingSourcesCount: 2,
	}, now)

	// S_open (5000) + I (4000) = 9000; S_close (4000) + O (4800 + 200) = 9000 => D = 0
	if acc.TotalInflowLitres != 4000 {
		t.Fatalf("expected total inflow 4000 (transfer excluded), got %.2f", acc.TotalInflowLitres)
	}
	if acc.UnexplainedDiffLitres != 0 {
		t.Fatalf("expected unexplained diff 0, got %.2f", acc.UnexplainedDiffLitres)
	}
	if acc.Status != StatusComplete {
		t.Fatalf("expected COMPLETE, got %s", acc.Status)
	}
}

func TestReconcileInsufficientEvidenceAndReviewRequired(t *testing.T) {
	now := time.Now().UTC()
	missing := Reconcile(ReconcileInput{
		BuildingID:        "b1",
		PeriodType:        PeriodDaily,
		HasOpeningStorage: false,
		HasClosingStorage: true,
	}, now)
	if missing.Status != StatusInsufficientEvidence {
		t.Fatalf("expected INSUFFICIENT_EVIDENCE, got %s", missing.Status)
	}

	discrepancy := Reconcile(ReconcileInput{
		BuildingID:           "b1",
		PeriodType:           PeriodDaily,
		HasOpeningStorage:    true,
		OpeningStorageLitres: 10000,
		HasClosingStorage:    true,
		ClosingStorageLitres: 2000,
		Outflows:             []OutflowItem{{ConsumptionLitres: 3000, VerificationState: "ACCEPT"}},
	}, now)
	// 10000 - (2000 + 3000) = 5000 unexplained
	if discrepancy.Status != StatusReviewRequired || discrepancy.UnexplainedDiffLitres != 5000 {
		t.Fatalf("expected REVIEW_REQUIRED with diff 5000, got %s / %.2f", discrepancy.Status, discrepancy.UnexplainedDiffLitres)
	}
}
