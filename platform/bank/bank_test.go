package bank

import "testing"

func TestDiscoverEligibleSurplus(t *testing.T) {
	p := Participant{
		BuildingID:          "b1",
		Status:              "ACTIVE",
		AllowSurplusSharing: true,
		EssentialReserveL:   3000,
		SafetyMarginL:       1000,
	}

	if got := DiscoverEligibleSurplus(p, 10000, 4000, 0.95); got != 2000 {
		t.Fatalf("expected 2000L eligible surplus, got %.2f", got)
	}

	if got := DiscoverEligibleSurplus(p, 10000, 4000, 0.4); got != 0 {
		t.Fatalf("expected 0 when verification confidence low, got %.2f", got)
	}

	p.AllowSurplusSharing = false
	if got := DiscoverEligibleSurplus(p, 10000, 4000, 1.0); got != 0 {
		t.Fatalf("expected 0 when sharing disabled, got %.2f", got)
	}
}
