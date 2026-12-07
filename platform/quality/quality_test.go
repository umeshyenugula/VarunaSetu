package quality

import (
	"testing"
	"time"
)

func TestQualityPolicy(t *testing.T) {
	now := time.Now().UTC()
	sensorOnly := EvaluatePolicy(QualityReading{PH: 7.2, TurbidityNTU: 0.5, ConductivityUS: 300, EvidenceLevel: LevelSensorScreened, ObservedAt: now})
	if sensorOnly.EligiblePotable || sensorOnly.Classification != "NON_POTABLE_RWH" {
		t.Fatalf("sensor-screened water must not be classified potable: %+v", sensorOnly)
	}
	lab := EvaluatePolicy(QualityReading{PH: 7.2, TurbidityNTU: 0.5, ConductivityUS: 300, EvidenceLevel: LevelLabConfirmed, ObservedAt: now})
	if !lab.EligiblePotable || lab.Classification != "POTABLE" {
		t.Fatalf("expected lab-confirmed potable: %+v", lab)
	}
	bad := EvaluatePolicy(QualityReading{PH: 4.5, TurbidityNTU: 25, ConductivityUS: 300, EvidenceLevel: LevelLabConfirmed, ObservedAt: now})
	if bad.Classification != "RESTRICTED" {
		t.Fatalf("expected RESTRICTED, got %+v", bad)
	}
}
