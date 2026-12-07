package reputation

import (
	"testing"
	"time"
)

func TestReputationDiversityAndOnset(t *testing.T) {
	now := time.Now().UTC()
	reg := NewRegistry()
	rec := reg.RecordOutcome("dev-1", "org-a", "QUARANTINE", true, false, now)
	if rec.Score >= 0.75 {
		t.Fatalf("expected score drop on quarantine+replay, got %.4f", rec.Score)
	}

	// Single-org cluster must fail diversity quorum when 2 orgs required
	div := CheckQuorumDiversity([]PeerMeta{
		{DeviceID: "d1", OrganisationID: "org-a", CellID: "c1"},
		{DeviceID: "d2", OrganisationID: "org-a", CellID: "c1"},
		{DeviceID: "d3", OrganisationID: "org-a", CellID: "c1"},
	}, 3, 2)
	if div.MeetsQuorum {
		t.Fatal("expected single-org cluster to fail 2-org diversity check")
	}

	onset := DetectOnset(0.0, 2.5, 0.5)
	if !onset.IsOnset || onset.AdaptiveZThreshold != 4.5 {
		t.Fatalf("expected rising rain onset detection, got %+v", onset)
	}
}
