package verifier

import (
	"fmt"
	"testing"
	"time"
)

var t0 = time.Date(2026, 11, 7, 12, 0, 0, 0, time.UTC)

const (
	testRoofM2   = 100.0
	testCoeff    = 1.0
	testCapacity = 1e6
)

func rd(device, cell string, ts time.Time, mm, radar float64) Reading {
	return Reading{
		DeviceID:       device,
		Timestamp:      ts,
		ClaimedLitres:  mm * testRoofM2 * testCoeff,
		RoofAreaM2:     testRoofM2,
		RunoffCoeff:    testCoeff,
		StoredLitres:   0,
		CapacityLitres: testCapacity,
		RadarMM:        radar,
		CellID:         cell,
	}
}

func newVerifier(t testing.TB, mutate ...func(*Config)) *Verifier {
	t.Helper()
	cfg := DefaultConfig()
	for _, m := range mutate {
		m(&cfg)
	}
	v, err := New(cfg)
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	return v
}

func seed(v *Verifier, cell, prefix string, ts time.Time, radar float64, depths ...float64) {
	for i, mm := range depths {
		v.Evaluate(rd(fmt.Sprintf("%s-%d", prefix, i), cell, ts, mm, radar))
	}
}

func windowLen(v *Verifier, cell string) int {
	c := v.lookupCell(cell)
	if c == nil {
		return 0
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	return len(c.obs)
}

func windowObs(v *Verifier, cell, device string) (observation, bool) {
	c := v.lookupCell(cell)
	if c == nil {
		return observation{}, false
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	for _, o := range c.obs {
		if o.device == device {
			return o, true
		}
	}
	return observation{}, false
}

func escrowScenario(t *testing.T, mutate ...func(*Config)) *Verifier {
	t.Helper()
	v := newVerifier(t, mutate...)
	seed(v, "A", "peer", t0, 0, 8, 8.25, 7.75, 8)
	got := v.Evaluate(rd("claimant", "A", t0, 8, 0))
	if got.State != StateProvisionalEscrow || got.Reason != ReasonRadarPeerConflictEscrow {
		t.Fatalf("scenario setup: got %s/%s, want PROVISIONAL_ESCROW/RADAR_PEER_CONFLICT_ESCROW", got.State, got.Reason)
	}
	if n := v.PendingEscrows(); n != 1 {
		t.Fatalf("scenario setup: PendingEscrows = %d, want 1", n)
	}
	return v
}
