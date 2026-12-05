package sensors

import (
	"testing"
	"time"
)

func TestClassifyHealth(t *testing.T) {
	now := time.Date(2026, 12, 5, 12, 0, 0, 0, time.UTC)
	recent := now.Add(-10 * time.Minute)
	old := now.Add(-5 * time.Hour)
	due := now.Add(-24 * time.Hour)
	drift := 0.25

	if got := ClassifyHealth(DeviceHealth{}, true, now, 0); got != HealthRevoked {
		t.Fatalf("expected REVOKED, got %s", got)
	}
	if got := ClassifyHealth(DeviceHealth{}, false, now, 0); got != HealthUnknown {
		t.Fatalf("expected UNKNOWN when never seen, got %s", got)
	}
	if got := ClassifyHealth(DeviceHealth{LastSeenAt: &old}, false, now, 0); got != HealthOffline {
		t.Fatalf("expected OFFLINE, got %s", got)
	}
	if got := ClassifyHealth(DeviceHealth{LastSeenAt: &recent, CalibrationDueAt: &due}, false, now, 0); got != HealthCalibrationRequired {
		t.Fatalf("expected CALIBRATION_REQUIRED, got %s", got)
	}
	if got := ClassifyHealth(DeviceHealth{LastSeenAt: &recent, DriftScore: &drift}, false, now, 0); got != HealthDegraded {
		t.Fatalf("expected DEGRADED on drift, got %s", got)
	}
	if got := ClassifyHealth(DeviceHealth{LastSeenAt: &recent}, false, now, 0); got != HealthHealthy {
		t.Fatalf("expected HEALTHY, got %s", got)
	}
}
