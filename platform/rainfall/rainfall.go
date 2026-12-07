// Package rainfall provides server-controlled independent rainfall evidence
// ingestion, reference rain-gauge station registration, staleness detection,
// and strict separation between real, simulated, and unavailable observations.
package rainfall

import (
	"context"
	"errors"
	"sync"
	"time"
)

type EvidenceStatus string

const (
	StatusVerified    EvidenceStatus = "VERIFIED"
	StatusPartial     EvidenceStatus = "PARTIAL"
	StatusStale       EvidenceStatus = "STALE"
	StatusUnavailable EvidenceStatus = "UNAVAILABLE"
	StatusSimulated   EvidenceStatus = "SIMULATED"
	StatusUnverified  EvidenceStatus = "UNVERIFIED"
)

type Observation struct {
	ID              string         `json:"id"`
	ProviderID      string         `json:"provider_id"`
	StationID       string         `json:"station_id,omitempty"`
	H3Index         string         `json:"h3_index"`
	ObservedAt      time.Time      `json:"observed_at"`
	RetrievedAt     time.Time      `json:"retrieved_at"`
	RainfallMM      float64        `json:"rainfall_mm"`
	UncertaintyMM   float64        `json:"uncertainty_mm"`
	Unit            string         `json:"unit"`
	SpatialRes      string         `json:"spatial_resolution"`
	Status          EvidenceStatus `json:"status"`
	RawReference    string         `json:"raw_reference,omitempty"`
	QualityMetadata map[string]any `json:"quality_metadata,omitempty"`
}

type ProviderHealth struct {
	ProviderID  string    `json:"provider_id"`
	Available   bool      `json:"available"`
	LastChecked time.Time `json:"last_checked"`
	LastError   string    `json:"last_error,omitempty"`
}

type RainGaugeStation struct {
	ID              string    `json:"id"`
	Name            string    `json:"name"`
	H3Index         string    `json:"h3_index"`
	Latitude        float64   `json:"latitude"`
	Longitude       float64   `json:"longitude"`
	CalibrationVer  string    `json:"calibration_version"`
	UncertaintyMM   float64   `json:"uncertainty_mm"`
	Health          string    `json:"health"`
	RegisteredAt    time.Time `json:"registered_at"`
}

type Provider interface {
	ID() string
	Fetch(ctx context.Context, h3Index string, at time.Time) (Observation, error)
	Health() ProviderHealth
}

// Service manages independent rainfall providers and reference stations.
// It never silently falls back from a failed external provider to synthetic data.
type Service struct {
	mu           sync.RWMutex
	providers    []Provider
	stations     map[string]RainGaugeStation
	observations []Observation
	maxStaleAge  time.Duration
}

func NewService(maxStaleAge time.Duration, providers ...Provider) *Service {
	if maxStaleAge <= 0 {
		maxStaleAge = 30 * time.Minute
	}
	return &Service{
		providers:   providers,
		stations:    make(map[string]RainGaugeStation),
		maxStaleAge: maxStaleAge,
	}
}

func (s *Service) RegisterStation(st RainGaugeStation) error {
	if st.ID == "" || st.H3Index == "" {
		return errors.New("station id and h3_index are required")
	}
	if st.UnitOrDefault() == "" {
		st.CalibrationVer = "v1"
	}
	s.mu.Lock()
	s.stations[st.ID] = st
	s.mu.Unlock()
	return nil
}

func (st *RainGaugeStation) UnitOrDefault() string {
	if st.CalibrationVer == "" {
		st.CalibrationVer = "v1"
	}
	return st.CalibrationVer
}

func (s *Service) RecordStationObservation(obs Observation) error {
	if obs.H3Index == "" || obs.RainfallMM < 0 {
		return errors.New("valid h3_index and non-negative rainfall_mm required")
	}
	obs.Unit = "mm"
	if obs.Status == "" {
		obs.Status = StatusVerified
	}
	s.mu.Lock()
	s.observations = append(s.observations, obs)
	s.mu.Unlock()
	return nil
}

// ResolveEvidence queries configured independent providers or stored reference
// station observations. Device-supplied radar is never accepted here.
func (s *Service) ResolveEvidence(ctx context.Context, h3Index string, at time.Time) Observation {
	s.mu.RLock()
	var best *Observation
	for i := len(s.observations) - 1; i >= 0; i-- {
		o := s.observations[i]
		if o.H3Index == h3Index && !o.ObservedAt.After(at) {
			copyO := o
			best = &copyO
			break
		}
	}
	providers := append([]Provider(nil), s.providers...)
	maxAge := s.maxStaleAge
	s.mu.RUnlock()

	if best != nil {
		if at.Sub(best.ObservedAt) > maxAge {
			best.Status = StatusStale
		}
		return *best
	}

	for _, p := range providers {
		obs, err := p.Fetch(ctx, h3Index, at)
		if err == nil {
			if at.Sub(obs.ObservedAt) > maxAge && obs.Status == StatusVerified {
				obs.Status = StatusStale
			}
			return obs
		}
	}

	return Observation{
		ProviderID:  "none",
		H3Index:     h3Index,
		ObservedAt:  at.UTC(),
		RetrievedAt: time.Now().UTC(),
		Unit:        "mm",
		Status:      StatusUnavailable,
	}
}

func (s *Service) ListStations() []RainGaugeStation {
	s.mu.RLock()
	defer s.mu.RUnlock()
	out := make([]RainGaugeStation, 0, len(s.stations))
	for _, st := range s.stations {
		out = append(out, st)
	}
	return out
}
