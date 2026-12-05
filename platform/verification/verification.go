// Package verification extends VarunaSetu's verification engine with
// source-specific policies (municipal, borewell, tanker, tank_level, rainwater)
// and structured evidence provenance, while preserving hydroledger/verifier.
package verification

import (
	"math"
	"time"

	"hydroledger-prototype/hydroledger/verifier"
)

type EvidenceRecord struct {
	ID                 string         `json:"id"`
	OrganisationID     string         `json:"organisation_id,omitempty"`
	BuildingID         string         `json:"building_id"`
	EntityType         string         `json:"entity_type"`
	EntityID           string         `json:"entity_id"`
	SourceType         string         `json:"source_type"`
	DeviceID           string         `json:"device_id,omitempty"`
	MeterID            string         `json:"meter_id,omitempty"`
	ObservedAt         time.Time      `json:"observed_at"`
	Unit               string         `json:"unit"`
	Boundary           string         `json:"measurement_boundary"`
	CalibrationVersion string         `json:"calibration_version"`
	Decision           string         `json:"verification_decision"` // ACCEPT | PROVISIONAL_ESCROW | QUARANTINE
	ReasonCodes        []string       `json:"reason_codes"`
	ReferenceEvidence  map[string]any `json:"reference_evidence,omitempty"`
	ConfidenceMetadata map[string]any `json:"confidence_metadata,omitempty"`
	LedgerSeq          *int64         `json:"ledger_seq,omitempty"`
	CreatedAt          time.Time      `json:"created_at"`
}

type SourceVerificationInput struct {
	BuildingID          string
	OrganisationID      string
	SourceType          string // municipal | borewell | tanker | rainwater | tank_level
	DeviceID            string
	MeterID             string
	DeviceEnrolled      bool
	DeviceRevoked       bool
	SignatureValid      bool
	FreshnessValid      bool
	Unit                string
	VolumeLitres        float64
	MaxPlausibleLitres  float64 // 0 means no upper cap configured
	CalibrationExpired  bool
	CalibrationVersion  string
	DriftScore          *float64 // optional; nil if unknown
	SupplyInterrupted   bool     // for municipal
	HasIndependentProof bool     // for tanker
	TankDeltaLitres     *float64
	ObservedAt          time.Time
	MeasurementBoundary string
}

type SourceVerificationResult struct {
	Decision    string         `json:"decision"`
	ReasonCodes []string       `json:"reason_codes"`
	Confidence  float64        `json:"confidence"`
	Evidence    EvidenceRecord `json:"evidence"`
}

// VerifySourceMeasurement evaluates source-specific physical plausibility,
// device identity status, calibration validity, and cross-meter consistency.
// Anomalies are flagged with clear reason codes and never labeled as fraud.
func VerifySourceMeasurement(in SourceVerificationInput, now time.Time) SourceVerificationResult {
	var reasons []string
	decision := string(verifier.StateAccept)
	confidence := 1.0

	if in.DeviceID != "" {
		if !in.DeviceEnrolled {
			decision = string(verifier.StateQuarantine)
			reasons = append(reasons, "DEVICE_NOT_ENROLLED")
			confidence = 0.0
		} else if in.DeviceRevoked {
			decision = string(verifier.StateQuarantine)
			reasons = append(reasons, "DEVICE_REVOKED")
			confidence = 0.0
		}
		if !in.SignatureValid {
			decision = string(verifier.StateQuarantine)
			reasons = append(reasons, "INVALID_SIGNATURE")
			confidence = 0.0
		}
		if !in.FreshnessValid && decision != string(verifier.StateQuarantine) {
			decision = string(verifier.StateProvisionalEscrow)
			reasons = append(reasons, "STALE_OR_DELAYED_TELEMETRY")
			confidence = math.Min(confidence, 0.5)
		}
	}

	if in.Unit != "" && in.Unit != "litres" && in.Unit != "L" && in.Unit != "m3" {
		decision = string(verifier.StateQuarantine)
		reasons = append(reasons, "UNIT_MISMATCH")
		confidence = 0.0
	}

	if math.IsNaN(in.VolumeLitres) || math.IsInf(in.VolumeLitres, 0) || in.VolumeLitres < 0 {
		decision = string(verifier.StateQuarantine)
		reasons = append(reasons, "INVALID_MEASUREMENT_RANGE")
		confidence = 0.0
	}

	if in.MaxPlausibleLitres > 0 && in.VolumeLitres > in.MaxPlausibleLitres {
		decision = string(verifier.StateQuarantine)
		reasons = append(reasons, "PHYSICAL_PLAUSIBILITY_EXCEEDED")
		confidence = math.Min(confidence, 0.1)
	}

	if in.CalibrationExpired && decision == string(verifier.StateAccept) {
		decision = string(verifier.StateProvisionalEscrow)
		reasons = append(reasons, "CALIBRATION_EXPIRED")
		confidence = math.Min(confidence, 0.6)
	}

	if in.DriftScore != nil && *in.DriftScore > 0.15 {
		if decision == string(verifier.StateAccept) {
			decision = string(verifier.StateProvisionalEscrow)
		}
		reasons = append(reasons, "SENSOR_DRIFT_WARNING")
		confidence = math.Min(confidence, 0.55)
	}

	// Source-specific policies
	switch in.SourceType {
	case "municipal":
		if in.SupplyInterrupted && in.VolumeLitres > 50 {
			if decision == string(verifier.StateAccept) {
				decision = string(verifier.StateProvisionalEscrow)
			}
			reasons = append(reasons, "MUNICIPAL_INFLOW_DURING_INTERRUPTION")
			confidence = math.Min(confidence, 0.45)
		}
	case "tanker":
		if !in.HasIndependentProof && decision == string(verifier.StateAccept) {
			decision = string(verifier.StateProvisionalEscrow)
			reasons = append(reasons, "TANKER_RECEIPT_ONLY_UNVERIFIED")
			confidence = math.Min(confidence, 0.5)
		}
		if in.TankDeltaLitres != nil && in.VolumeLitres > 0 {
			diff := math.Abs(in.VolumeLitres - *in.TankDeltaLitres)
			if diff > math.Max(150.0, in.VolumeLitres*0.10) {
				decision = string(verifier.StateQuarantine)
				reasons = append(reasons, "TANKER_TANK_DELTA_MISMATCH")
				confidence = math.Min(confidence, 0.2)
			}
		}
	}

	if len(reasons) == 0 {
		reasons = append(reasons, "SOURCE_VERIFIED_OK")
	}
	if in.CalibrationVersion == "" {
		in.CalibrationVersion = "v1"
	}
	if in.Unit == "" {
		in.Unit = "litres"
	}
	if in.MeasurementBoundary == "" {
		in.MeasurementBoundary = "building_inlet"
	}

	ev := EvidenceRecord{
		OrganisationID:     in.OrganisationID,
		BuildingID:         in.BuildingID,
		EntityType:         "source_measurement",
		SourceType:         in.SourceType,
		DeviceID:           in.DeviceID,
		MeterID:            in.MeterID,
		ObservedAt:         in.ObservedAt.UTC(),
		Unit:               in.Unit,
		Boundary:           in.MeasurementBoundary,
		CalibrationVersion: in.CalibrationVersion,
		Decision:           decision,
		ReasonCodes:        reasons,
		ReferenceEvidence: map[string]any{
			"supply_interrupted":    in.SupplyInterrupted,
			"has_independent_proof": in.HasIndependentProof,
			"tank_delta_litres":     in.TankDeltaLitres,
		},
		ConfidenceMetadata: map[string]any{
			"confidence":    confidence,
			"drift_score":   in.DriftScore,
			"crypto_note":   "Ed25519 signature proves key possession and payload integrity, not physical truth",
		},
		CreatedAt: now.UTC(),
	}

	return SourceVerificationResult{
		Decision:    decision,
		ReasonCodes: reasons,
		Confidence:  confidence,
		Evidence:    ev,
	}
}
