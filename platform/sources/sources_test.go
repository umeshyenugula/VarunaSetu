package sources

import (
	"testing"
)

func TestComputeExtractionFromCumulative(t *testing.T) {
	vol, err := ComputeExtractionFromCumulative(1000, 1250, 1.02, 0)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if vol != 255.0 {
		t.Fatalf("got %.4f, want 255.0", vol)
	}
	if _, err := ComputeExtractionFromCumulative(500, 400, 1.0, 0); err == nil {
		t.Fatal("expected error when cumulative reading decreases")
	}
}

func TestEvaluateTankerDelivery(t *testing.T) {
	// Invoice only -> UNVERIFIED / PROVISIONAL_ESCROW
	td1 := &TankerDelivery{ClaimedLitres: 10000, ReceiptRef: "INV-001"}
	if err := EvaluateTankerDelivery(td1, 0.05); err != nil {
		t.Fatal(err)
	}
	if td1.DiscrepancyStatus != "UNVERIFIED" || td1.VerificationState != "PROVISIONAL_ESCROW" {
		t.Fatalf("unexpected status for receipt-only: %+v", td1)
	}

	// Matched receiving meter -> MATCHED / ACCEPT
	m2 := 9800.0
	td2 := &TankerDelivery{ClaimedLitres: 10000, MeasuredLitres: &m2}
	_ = EvaluateTankerDelivery(td2, 0.05)
	if td2.DiscrepancyStatus != "MATCHED" || td2.VerificationState != "ACCEPT" {
		t.Fatalf("expected MATCHED/ACCEPT, got %+v", td2)
	}

	// Large discrepancy -> DISCREPANCY_DETECTED / QUARANTINE
	m3 := 6500.0
	td3 := &TankerDelivery{ClaimedLitres: 10000, MeasuredLitres: &m3}
	_ = EvaluateTankerDelivery(td3, 0.05)
	if td3.DiscrepancyStatus != "DISCREPANCY_DETECTED" || td3.VerificationState != "QUARANTINE" || td3.DiscrepancyLitres != 3500 {
		t.Fatalf("expected discrepancy 3500, got %+v", td3)
	}
}
