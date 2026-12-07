package uncertainty

import "testing"

func TestUncertaintyPropagation(t *testing.T) {
	m1 := New(1000, 0.02, 5, "litres", "HEALTHY")
	m2 := New(500, 0.05, 5, "litres", "CALIBRATION_EXPIRED")
	sum := PropagateSum("litres", m1, m2)
	if sum.Nominal != 1500 || sum.AbsError <= 20 {
		t.Fatalf("unexpected propagated sum: %+v", sum)
	}
}
