// Package quality manages sensor-screened and laboratory-confirmed water
// quality evidence and enforces potable vs non-potable sharing policies.
package quality

import "time"

type EvidenceLevel string

const (
	LevelSensorScreened EvidenceLevel = "SENSOR_SCREENED"
	LevelLabConfirmed   EvidenceLevel = "LAB_CONFIRMED"
)

type QualityReading struct {
	ID             string        `json:"id"`
	BuildingID     string        `json:"building_id"`
	SourceID       string        `json:"source_id,omitempty"`
	PH             float64       `json:"ph"`
	TurbidityNTU   float64       `json:"turbidity_ntu"`
	ConductivityUS float64       `json:"conductivity_us"`
	TemperatureC   float64       `json:"temperature_c"`
	EvidenceLevel  EvidenceLevel `json:"evidence_level"`
	LabCertRef     string        `json:"lab_cert_ref,omitempty"`
	ObservedAt     time.Time     `json:"observed_at"`
}

type PolicyDecision struct {
	Classification string   `json:"classification"` // POTABLE | NON_POTABLE_RWH | TREATED_GREYWATER | RESTRICTED
	EligiblePotable bool    `json:"eligible_potable"`
	ReasonCodes    []string `json:"reason_codes"`
}

// EvaluatePolicy classifies water quality without ever assuming water is potable
// merely because its volume is verified. Potable classification requires
// laboratory confirmation in addition to parameter bounds.
func EvaluatePolicy(q QualityReading) PolicyDecision {
	var reasons []string
	if q.PH < 6.5 || q.PH > 8.5 {
		reasons = append(reasons, "PH_OUT_OF_RANGE")
	}
	if q.TurbidityNTU > 10.0 {
		reasons = append(reasons, "HIGH_TURBIDITY")
	}
	if q.ConductivityUS > 2000.0 {
		reasons = append(reasons, "HIGH_CONDUCTIVITY")
	}
	if len(reasons) > 0 {
		return PolicyDecision{
			Classification:  "RESTRICTED",
			EligiblePotable: false,
			ReasonCodes:     reasons,
		}
	}
	if q.EvidenceLevel == LevelLabConfirmed && q.TurbidityNTU <= 1.0 && q.ConductivityUS <= 800.0 {
		return PolicyDecision{
			Classification:  "POTABLE",
			EligiblePotable: true,
			ReasonCodes:     []string{"LAB_CONFIRMED_POTABLE"},
		}
	}
	return PolicyDecision{
		Classification:  "NON_POTABLE_RWH",
		EligiblePotable: false,
		ReasonCodes:     []string{"SENSOR_SCREENED_NON_POTABLE_ONLY"},
	}
}
