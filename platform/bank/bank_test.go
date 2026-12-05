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
	// Full 10000L tank with 4000L 24h demand + 3000L reserve + 1000L safety => 2000L eligible surplus
	if got := DiscoverEligibleSurplus(p, 10000, 4000, 0.95); got != 2000 {
		t.Fatalf("expected 2000L eligible surplus, got %.2f", got)
	}
	// Low verification confidence blocks surplus sharing
	if got := DiscoverEligibleSurplus(p, 10000, 4000, 0.4); got != 0 {
		t.Fatalf("expected 0 when verification confidence low, got %.2f", got)
	}
	// Disabled permission blocks surplus sharing
	p.AllowSurplusSharing = false
	if got := DiscoverEligibleSurplus(p, 10000, 4000, 1.0); got != 0 {
		t.Fatalf("expected 0 when sharing disabled, got %.2f", got)
	}
}
