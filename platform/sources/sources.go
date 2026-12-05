// Package sources implements multi-source water intelligence for municipal,
// borewell/groundwater, water tanker, and rainwater harvesting sources.
package sources

import (
	"errors"
	"fmt"
	"math"
	"time"
)

type SourceType string

const (
	SourceMunicipal SourceType = "municipal"
	SourceBorewell  SourceType = "borewell"
	SourceTanker    SourceType = "tanker"
	SourceRainwater SourceType = "rainwater"
)

var validSources = map[SourceType]bool{
	SourceMunicipal: true,
	SourceBorewell:  true,
	SourceTanker:    true,
	SourceRainwater: true,
}

func IsValidSourceType(s SourceType) bool {
	return validSources[s]
}

type WaterSource struct {
	ID                  string         `json:"id"`
	BuildingID          string         `json:"building_id"`
	OrganisationID      string         `json:"organisation_id"`
	SourceType          SourceType     `json:"source_type"`
	Name                string         `json:"name"`
	ExternalRef         string         `json:"external_ref,omitempty"`
	MeasurementBoundary string         `json:"measurement_boundary"`
	SupplySchedule      map[string]any `json:"supply_schedule,omitempty"`
	Metadata            map[string]any `json:"metadata,omitempty"`
	Active              bool           `json:"active"`
	ArchivedAt          *time.Time     `json:"archived_at,omitempty"`
	CreatedAt           time.Time      `json:"created_at"`
	UpdatedAt           time.Time      `json:"updated_at"`
}

type Meter struct {
	ID                  string     `json:"id"`
	BuildingID          string     `json:"building_id"`
	OrganisationID      string     `json:"organisation_id"`
	WaterSourceID       string     `json:"water_source_id,omitempty"`
	TankID              string     `json:"tank_id,omitempty"`
	DeviceID            string     `json:"device_id,omitempty"`
	MeterType           string     `json:"meter_type"`
	SerialNumber        string     `json:"serial_number,omitempty"`
	Unit                string     `json:"unit"`
	MeasurementBoundary string     `json:"measurement_boundary"`
	CalibrationVersion  string     `json:"calibration_version"`
	InstalledAt         time.Time  `json:"installed_at"`
	ArchivedAt          *time.Time `json:"archived_at,omitempty"`
	CreatedAt           time.Time  `json:"created_at"`
}

type MeterCalibration struct {
	ID           string     `json:"id"`
	MeterID      string     `json:"meter_id"`
	Version      string     `json:"version"`
	Factor       float64    `json:"factor"`
	OffsetValue  float64    `json:"offset_value"`
	ValidFrom    time.Time  `json:"valid_from"`
	ValidUntil   *time.Time `json:"valid_until,omitempty"`
	CalibratedBy string     `json:"calibrated_by,omitempty"`
	Notes        string     `json:"notes,omitempty"`
	CreatedAt    time.Time  `json:"created_at"`
}

type SourceMeasurement struct {
	ID                  string         `json:"id"`
	BuildingID          string         `json:"building_id"`
	OrganisationID      string         `json:"organisation_id"`
	WaterSourceID       string         `json:"water_source_id"`
	MeterID             string         `json:"meter_id,omitempty"`
	DeviceID            string         `json:"device_id,omitempty"`
	SourceType          SourceType     `json:"source_type"`
	ReadingType         string         `json:"reading_type"` // interval_volume | cumulative | supply_interruption
	CumulativeValue     *float64       `json:"cumulative_value,omitempty"`
	VolumeLitres        float64        `json:"volume_litres"`
	Unit                string         `json:"unit"`
	MeasurementBoundary string         `json:"measurement_boundary"`
	ReadingTime         time.Time      `json:"reading_time"`
	ReceivedAt          time.Time      `json:"received_at"`
	EvidenceSource      string         `json:"evidence_source"`
	VerificationState   string         `json:"verification_state"`
	VerificationReason  string         `json:"verification_reason"`
	ConfidenceScore     float64        `json:"confidence_score"`
	IsSimulated         bool           `json:"is_simulated"`
	Metadata            map[string]any `json:"metadata,omitempty"`
}

type TankerDelivery struct {
	ID                string    `json:"id"`
	BuildingID        string    `json:"building_id"`
	OrganisationID    string    `json:"organisation_id"`
	WaterSourceID     string    `json:"water_source_id"`
	DeliveryRef       string    `json:"delivery_ref"`
	SupplierRef       string    `json:"supplier_ref,omitempty"`
	DeliveryTime      time.Time `json:"delivery_time"`
	ClaimedLitres     float64   `json:"claimed_litres"`
	MeasuredLitres    *float64  `json:"measured_litres,omitempty"`
	TankDeltaLitres   *float64  `json:"tank_delta_litres,omitempty"`
	ReceiptRef        string    `json:"receipt_ref,omitempty"`
	DiscrepancyLitres float64   `json:"discrepancy_litres"`
	DiscrepancyStatus string    `json:"discrepancy_status"` // MATCHED | DISCREPANCY_DETECTED | UNVERIFIED | PENDING_EVIDENCE
	VerificationState string    `json:"verification_state"` // ACCEPT | PROVISIONAL_ESCROW | QUARANTINE
	IsSimulated       bool      `json:"is_simulated"`
	Notes             string    `json:"notes,omitempty"`
	CreatedAt         time.Time `json:"created_at"`
}

type RainwaterHarvestingAsset struct {
	ID                 string    `json:"id"`
	BuildingID         string    `json:"building_id"`
	RoofAreaM2         float64   `json:"roof_area_m2"`
	RoofSurfaceType    string    `json:"roof_surface_type"`
	RunoffCoeff        float64   `json:"runoff_coeff"`
	CollectionMeterID  string    `json:"collection_meter_id,omitempty"`
	StorageTankID      string    `json:"storage_tank_id,omitempty"`
	RechargePitMeterID string    `json:"recharge_pit_meter_id,omitempty"`
	OverflowMeterID    string    `json:"overflow_meter_id,omitempty"`
	CreatedAt          time.Time `json:"created_at"`
	UpdatedAt          time.Time `json:"updated_at"`
}

// ComputeExtractionFromCumulative calculates calibrated extraction volume from
// two consecutive cumulative meter readings. It does not claim aquifer recharge.
func ComputeExtractionFromCumulative(prevCumulative, currCumulative, factor, offset float64) (float64, error) {
	if factor <= 0 {
		factor = 1.0
	}
	if currCumulative < prevCumulative {
		return 0, fmt.Errorf("cumulative reading decreased (prev=%.4f, curr=%.4f)", prevCumulative, currCumulative)
	}
	rawDelta := currCumulative - prevCumulative
	calibrated := rawDelta*factor + offset
	if calibrated < 0 {
		calibrated = 0
	}
	return math.Round(calibrated*10000) / 10000, nil
}

// EvaluateTankerDelivery compares claimed delivery quantity against independent
// receiving-meter or tank-level evidence. A tanker invoice alone is never treated
// as independent proof of delivered volume.
func EvaluateTankerDelivery(td *TankerDelivery, toleranceFrac float64) error {
	if td.ClaimedLitres < 0 {
		return errors.New("claimed_litres cannot be negative")
	}
	if toleranceFrac <= 0 {
		toleranceFrac = 0.05 // 5% default meter/level tolerance
	}
	var independent *float64
	if td.MeasuredLitres != nil {
		independent = td.MeasuredLitres
	} else if td.TankDeltaLitres != nil {
		independent = td.TankDeltaLitres
	}

	if independent == nil {
		td.DiscrepancyLitres = 0
		td.DiscrepancyStatus = "UNVERIFIED"
		td.VerificationState = "PROVISIONAL_ESCROW"
		return nil
	}

	diff := td.ClaimedLitres - *independent
	td.DiscrepancyLitres = math.Round(diff*10000) / 10000
	allowed := math.Max(100.0, td.ClaimedLitres*toleranceFrac)
	if math.Abs(diff) <= allowed {
		td.DiscrepancyStatus = "MATCHED"
		td.VerificationState = "ACCEPT"
	} else {
		td.DiscrepancyStatus = "DISCREPANCY_DETECTED"
		td.VerificationState = "QUARANTINE"
	}
	return nil
}

// ExpectedRunoffLitres estimates theoretical roof runoff (not measured collection).
func ExpectedRunoffLitres(rainfallMM, roofAreaM2, runoffCoeff float64) float64 {
	if rainfallMM <= 0 || roofAreaM2 <= 0 || runoffCoeff <= 0 {
		return 0
	}
	return math.Round(rainfallMM*roofAreaM2*runoffCoeff*10000) / 10000
}
