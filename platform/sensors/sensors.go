// Package sensors manages device inventory, enrollment, revocation,
// calibration tracking, maintenance records, and sensor health classification.
package sensors

import "time"

type HealthStatus string

const (
	HealthHealthy             HealthStatus = "HEALTHY"
	HealthDegraded            HealthStatus = "DEGRADED"
	HealthOffline             HealthStatus = "OFFLINE"
	HealthCalibrationRequired HealthStatus = "CALIBRATION_REQUIRED"
	HealthRevoked             HealthStatus = "REVOKED"
	HealthUnknown             HealthStatus = "UNKNOWN"
)

type DeviceRecord struct {
	ID             string     `json:"id"`
	BuildingID     string     `json:"building_id"`
	OrganisationID string     `json:"organisation_id,omitempty"`
	PublicKeyB64   string     `json:"public_key_base64"`
	RevokedAt      *time.Time `json:"revoked_at,omitempty"`
	CreatedAt      time.Time  `json:"created_at"`
}

type DeviceHealth struct {
	DeviceID              string       `json:"device_id"`
	BuildingID            string       `json:"building_id"`
	HealthStatus          HealthStatus `json:"health_status"`
	LastSeenAt            *time.Time   `json:"last_seen_at,omitempty"`
	BatteryPct            *float64     `json:"battery_pct,omitempty"` // nil when telemetry does not report battery
	DriftScore            *float64     `json:"drift_score,omitempty"`
	MissingReadingCount   int          `json:"missing_reading_count"`
	InvalidSignatureCount int          `json:"invalid_signature_count"`
	CalibrationDueAt      *time.Time   `json:"calibration_due_at,omitempty"`
	Notes                 string       `json:"notes,omitempty"`
	UpdatedAt             time.Time    `json:"updated_at"`
}

type MaintenanceRecord struct {
	ID             string     `json:"id"`
	OrganisationID string     `json:"organisation_id,omitempty"`
	BuildingID     string     `json:"building_id"`
	DeviceID       string     `json:"device_id,omitempty"`
	TankID         string     `json:"tank_id,omitempty"`
	RecordType     string     `json:"record_type"`
	Description    string     `json:"description"`
	PerformedBy    string     `json:"performed_by"`
	PerformedAt    time.Time  `json:"performed_at"`
	NextDueAt      *time.Time `json:"next_due_at,omitempty"`
	CreatedAt      time.Time  `json:"created_at"`
}

// ClassifyHealth determines sensor health strictly from observed telemetry,
// revocation, calibration, and connectivity signals without fabricating
// missing battery or condition values.
func ClassifyHealth(h DeviceHealth, revoked bool, now time.Time, offlineThreshold time.Duration) HealthStatus {
	if offlineThreshold <= 0 {
		offlineThreshold = 2 * time.Hour
	}
	if revoked {
		return HealthRevoked
	}
	if h.LastSeenAt == nil {
		return HealthUnknown
	}
	if now.Sub(*h.LastSeenAt) > offlineThreshold {
		return HealthOffline
	}
	if h.CalibrationDueAt != nil && now.After(*h.CalibrationDueAt) {
		return HealthCalibrationRequired
	}
	if (h.DriftScore != nil && *h.DriftScore > 0.15) ||
		h.InvalidSignatureCount > 0 ||
		h.MissingReadingCount >= 3 ||
		(h.BatteryPct != nil && *h.BatteryPct < 15.0) {
		return HealthDegraded
	}
	return HealthHealthy
}
