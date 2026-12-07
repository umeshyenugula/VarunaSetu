// Package bank implements the Operational Rainwater Bank, connecting building
// water accounts, eligible surplus discovery, demand registration, spatial
// allocation recommendations, and evidence-backed water credit updates.
package bank

import (
	"math"
	"time"
)

type Participant struct {
	ID                   string    `json:"id"`
	BuildingID           string    `json:"building_id"`
	OrganisationID       string    `json:"organisation_id,omitempty"`
	WardID               string    `json:"ward_id"`
	ParticipantType      string    `json:"participant_type"`
	AllowSurplusSharing  bool      `json:"allow_surplus_sharing"`
	AllowTankerReceiving bool      `json:"allow_tanker_receiving"`
	EssentialReserveL    float64   `json:"essential_reserve_litres"`
	SafetyMarginL        float64   `json:"safety_margin_litres"`
	Status               string    `json:"status"` // ACTIVE | SUSPENDED | INACTIVE
	EnrolledAt           time.Time `json:"enrolled_at"`
}

type SurplusOffer struct {
	ID                    string    `json:"id"`
	BuildingID            string    `json:"building_id"`
	WardID                string    `json:"ward_id"`
	EligibleSurplusLitres float64   `json:"eligible_surplus_litres"`
	WaterQualityStatus    string    `json:"water_quality_status"`
	EvidenceRef           string    `json:"evidence_ref"`
	Status                string    `json:"status"` // OPEN | MATCHED | FULFILLED | CANCELLED
	CreatedAt             time.Time `json:"created_at"`
}

type DemandRequest struct {
	ID              string    `json:"id"`
	BuildingID      string    `json:"building_id"`
	WardID          string    `json:"ward_id"`
	RequestedLitres float64   `json:"requested_litres"`
	RequiredQuality string    `json:"required_quality"`
	Priority        int       `json:"priority"`
	Status          string    `json:"status"` // OPEN | MATCHED | FULFILLED | CANCELLED
	CreatedAt       time.Time `json:"created_at"`
}

type TransferConfirmation struct {
	ID              string    `json:"id"`
	PlanID          string    `json:"plan_id,omitempty"`
	FromBuildingID  string    `json:"from_building_id"`
	ToBuildingID    string    `json:"to_building_id"`
	DeliveredLitres float64   `json:"delivered_litres"`
	EvidenceRef     string    `json:"evidence_ref"`
	CreditTxID           string    `json:"credit_tx_id,omitempty"`
	ConfirmedBy          string    `json:"confirmed_by"`
	ConfirmedAt          time.Time `json:"confirmed_at"`
	RecipientAcked       bool      `json:"recipient_acked"`
	RecipientAckedBy     string    `json:"recipient_acked_by,omitempty"`
	RecipientAckedAt     *time.Time `json:"recipient_acked_at,omitempty"`
}

// DiscoverEligibleSurplus calculates transferable surplus only after reserving
// essential storage, expected 24h demand, and safety margin, and only when
// participant permissions and evidence verification allow sharing.
func DiscoverEligibleSurplus(p Participant, closingStorageL, expectedDemand24hL, verifiedFraction float64) float64 {
	if p.Status != "ACTIVE" || !p.AllowSurplusSharing {
		return 0
	}
	if verifiedFraction < 0.7 {
		return 0
	}
	reserved := math.Max(0, p.EssentialReserveL) + math.Max(0, expectedDemand24hL) + math.Max(0, p.SafetyMarginL)
	surplus := closingStorageL - reserved
	if surplus <= 0 {
		return 0
	}
	return math.Round(surplus*100) / 100
}
