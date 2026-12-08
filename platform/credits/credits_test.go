package credits

import (
	"testing"
	"time"
)

func TestCreditLifecycleAndAntiDoubleSpend(t *testing.T) {
	now := time.Now().UTC()
	l := NewLedger()

	if _, err := l.Issue("tx0", IssueRequest{
		BuildingID: "b1", QuantityKL: 5, EvidenceRef: "ev0",
		VerificationState: "QUARANTINE", WaterQualityOK: true, Actor: "sys",
	}, now); err == nil {
		t.Fatal("expected quarantine issuance rejected")
	}

	tx1, err := l.Issue("tx1", IssueRequest{
		BuildingID: "b1", WardID: "w1", QuantityKL: 10, EvidenceRef: "ev1",
		VerificationState: "ACCEPT", MeasurementBoundary: "building_inlet", WaterQualityOK: true, Actor: "sys", IsSimulated: true,
	}, now)
	if err != nil {
		t.Fatalf("issue failed: %v", err)
	}

	if _, err := l.Issue("tx1-dup", IssueRequest{
		BuildingID: "b1", QuantityKL: 10, EvidenceRef: "ev1",
		VerificationState: "ACCEPT", WaterQualityOK: true, Actor: "sys",
	}, now); err == nil {
		t.Fatal("expected duplicate issuance blocked")
	}

	if _, err := l.Transfer("tx2", "b1", "b2", 4, "xfer-1", "op1", "auth-1", true, now); err != nil {
		t.Fatalf("transfer failed: %v", err)
	}
	if _, err := l.Transfer("tx3", "b1", "b2", 10, "xfer-2", "op1", "auth-1", true, now); err == nil {
		t.Fatal("expected insufficient balance error")
	}

	if _, err := l.Reverse("tx4", tx1.ID, "auditor", "test", now); err == nil {
		t.Fatal("expected insufficient balance to reverse tx1 after transfer")
	}
	if _, err := l.Reverse("tx5", "tx2", "auditor", "undo", now); err != nil {
		t.Fatalf("reverse tx2 failed: %v", err)
	}

	if err := l.Verify(); err != nil {
		t.Fatalf("ledger verify failed: %v", err)
	}
}
