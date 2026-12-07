// Package reputation implements deterministic bounded device reputation,
// collusion-resistant peer diversity checks, and rain-onset-aware evaluation.
package reputation

import (
	"math"
	"sync"
	"time"
)

const ModelVersion = "rep-v1.0"

type Record struct {
	DeviceID              string    `json:"device_id"`
	OrganisationID        string    `json:"organisation_id,omitempty"`
	ModelVersion          string    `json:"model_version"`
	Score                 float64   `json:"score"` // bounded [0.05, 1.0]
	AcceptedCount         int       `json:"accepted_count"`
	QuarantinedCount      int       `json:"quarantined_count"`
	GroundTruthFalseCount int       `json:"ground_truth_false_count"`
	ReplayAttempts        int       `json:"replay_attempts"`
	InvalidSignatures     int       `json:"invalid_signatures"`
	MissingCount          int       `json:"missing_count"`
	AppealsSucceeded      int       `json:"appeals_succeeded"`
	UpdatedAt             time.Time `json:"updated_at"`
}

type Registry struct {
	mu      sync.RWMutex
	records map[string]*Record
}

func NewRegistry() *Registry {
	return &Registry{records: make(map[string]*Record)}
}

func (r *Registry) Get(deviceID string) Record {
	r.mu.RLock()
	defer r.mu.RUnlock()
	rec, ok := r.records[deviceID]
	if !ok {
		return Record{DeviceID: deviceID, ModelVersion: ModelVersion, Score: 0.75}
	}
	return *rec
}

func (r *Registry) RecordOutcome(deviceID, orgID, outcome string, replay, invalidSig bool, now time.Time) Record {
	r.mu.Lock()
	defer r.mu.Unlock()
	rec, ok := r.records[deviceID]
	if !ok {
		rec = &Record{DeviceID: deviceID, OrganisationID: orgID, ModelVersion: ModelVersion, Score: 0.75}
		r.records[deviceID] = rec
	}
	switch outcome {
	case "ACCEPT":
		rec.AcceptedCount++
		rec.Score = math.Min(1.0, rec.Score+0.01)
	case "QUARANTINE":
		rec.QuarantinedCount++
		rec.Score = math.Max(0.05, rec.Score-0.06)
	}
	if replay {
		rec.ReplayAttempts++
		rec.Score = math.Max(0.05, rec.Score-0.08)
	}
	if invalidSig {
		rec.InvalidSignatures++
		rec.Score = math.Max(0.05, rec.Score-0.12)
	}
	rec.Score = math.Round(rec.Score*10000) / 10000
	rec.UpdatedAt = now.UTC()
	return *rec
}

func (r *Registry) RecordAppealSuccess(deviceID string, now time.Time) Record {
	r.mu.Lock()
	defer r.mu.Unlock()
	rec, ok := r.records[deviceID]
	if !ok {
		rec = &Record{DeviceID: deviceID, ModelVersion: ModelVersion, Score: 0.75}
		r.records[deviceID] = rec
	}
	rec.AppealsSucceeded++
	rec.Score = math.Min(1.0, math.Round((rec.Score+0.05)*10000)/10000)
	rec.UpdatedAt = now.UTC()
	return *rec
}

type PeerMeta struct {
	DeviceID       string
	OrganisationID string
	CellID         string
}

type DiversityResult struct {
	TotalPeers       int     `json:"total_peers"`
	UniqueDevices    int     `json:"unique_devices"`
	DistinctOrgs     int     `json:"distinct_orgs"`
	DistinctCells    int     `json:"distinct_cells"`
	MeetsQuorum      bool    `json:"meets_quorum"`
	DiversityScore   float64 `json:"diversity_score"`
	LimitationNotice string  `json:"limitation_notice"`
}

// CheckQuorumDiversity prevents duplicated device evidence or single-owner
// Sybil clusters from satisfying spatial corroboration on their own.
func CheckQuorumDiversity(peers []PeerMeta, minDistinctDevices, minDistinctOrgs int) DiversityResult {
	devs := map[string]bool{}
	orgs := map[string]bool{}
	cells := map[string]bool{}
	for _, p := range peers {
		if p.DeviceID != "" {
			devs[p.DeviceID] = true
		}
		if p.OrganisationID != "" {
			orgs[p.OrganisationID] = true
		}
		if p.CellID != "" {
			cells[p.CellID] = true
		}
	}
	meets := len(devs) >= minDistinctDevices && (minDistinctOrgs <= 0 || len(orgs) >= minDistinctOrgs)
	div := 0.0
	if len(peers) > 0 {
		div = math.Min(1.0, float64(len(devs)+len(orgs))/float64(2*len(peers)))
	}
	return DiversityResult{
		TotalPeers:       len(peers),
		UniqueDevices:    len(devs),
		DistinctOrgs:     len(orgs),
		DistinctCells:    len(cells),
		MeetsQuorum:      meets,
		DiversityScore:   math.Round(div*10000) / 10000,
		LimitationNotice: "Organizational diversity reduces single-owner collusion risk but does not guarantee complete Sybil resistance.",
	}
}

type OnsetEval struct {
	IsOnset            bool    `json:"is_onset"`
	AdaptiveZThreshold float64 `json:"adaptive_z_threshold"`
	Reason             string  `json:"reason"`
}

// DetectOnset relaxes the early-storm z-score threshold slightly (from 3.5 to 4.5)
// only when independent rainfall trend is positive, avoiding false rejections of
// honest first-reporters without blindly accepting arbitrary spikes.
func DetectOnset(prevRefRainMM, currRefRainMM, peerMedianMM float64) OnsetEval {
	if currRefRainMM > prevRefRainMM+0.5 && peerMedianMM < 2.0 {
		return OnsetEval{
			IsOnset:            true,
			AdaptiveZThreshold: 4.5,
			Reason:             "RISING_RAIN_ONSET_DETECTED",
		}
	}
	return OnsetEval{
		IsOnset:            false,
		AdaptiveZThreshold: 3.5,
		Reason:             "STEADY_OR_DRY_BASELINE",
	}
}
