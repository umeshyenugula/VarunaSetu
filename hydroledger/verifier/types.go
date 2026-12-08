package verifier

import "time"

type Reading struct {
	DeviceID       string
	Timestamp      time.Time
	ClaimedLitres  float64
	RoofAreaM2     float64
	RunoffCoeff    float64
	StoredLitres   float64
	CapacityLitres float64
	RadarMM        float64
	CellID         string
}

type State string

const (
	StateAccept            State = "ACCEPT"
	StateProvisionalEscrow State = "PROVISIONAL_ESCROW"
	StateQuarantine        State = "QUARANTINE"
)

type Reason string

const (
	ReasonRadarAndPeersAgree      Reason = "RADAR_AND_PEERS_AGREE"
	ReasonRadarPhysicsFallback    Reason = "RADAR_PHYSICS_FALLBACK_INSUFFICIENT_PEERS"
	ReasonInsufficientPeersReview Reason = "INSUFFICIENT_PEERS_REVIEW"
	ReasonRadarPeerConflictEscrow Reason = "RADAR_PEER_CONFLICT_ESCROW"
	ReasonSpatialPeerOutlier      Reason = "SPATIAL_PEER_OUTLIER"
	ReasonPhysicalBoundExceeded   Reason = "PHYSICAL_BOUND_EXCEEDED"
	ReasonInvalidInput            Reason = "INVALID_INPUT"
	ReasonEscrowCorroborated      Reason = "ESCROW_CORROBORATED"
	ReasonEscrowExpired           Reason = "ESCROW_EXPIRED_UNCORROBORATED"
	ReasonCapacityExceeded        Reason = "STORAGE_OR_CATCHMENT_CAPACITY_EXCEEDED"
)

type Decision struct {
	State  State
	Reason Reason

	RObsMM       float64
	RMaxMM       float64
	PeerCount    int
	PeerMedianMM float64
	PeerMADMM    float64
	ZScore       float64
}

type Resolution struct {
	DeviceID         string
	CellID           string
	ReadingTimestamp time.Time
	ResolvedAt       time.Time
	State            State
	Reason           Reason
}
