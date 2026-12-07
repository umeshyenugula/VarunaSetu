package rainfall

import (
	"context"
	"testing"
	"time"
)

func TestRainfallUnavailableAndStaleness(t *testing.T) {
	svc := NewService(15 * time.Minute)
	now := time.Date(2026, 12, 7, 10, 0, 0, 0, time.UTC)

	// No provider -> must return UNAVAILABLE, never fabricated rain
	obs := svc.ResolveEvidence(context.Background(), "8960a25a603ffff", now)
	if obs.Status != StatusUnavailable {
		t.Fatalf("expected UNAVAILABLE, got %s", obs.Status)
	}

	_ = svc.RecordStationObservation(Observation{
		ID: "obs-1", ProviderID: "manual-gauge", H3Index: "8960a25a603ffff",
		ObservedAt: now.Add(-45 * time.Minute), RainfallMM: 12.0, Status: StatusVerified,
	})
	stale := svc.ResolveEvidence(context.Background(), "8960a25a603ffff", now)
	if stale.Status != StatusStale {
		t.Fatalf("expected STALE for 45m old obs, got %s", stale.Status)
	}
}
