package verifier

import (
	"fmt"
	"math"
	"time"
)

type Config struct {
	Alpha  float64
	BetaMM float64

	MinPeers         int
	PeerMaxAge       time.Duration
	WindowMaxDevices int

	ZScale     float64
	MADFloorMM float64
	OutlierZ   float64

	PeerRainMM       float64
	CoherenceAbsMM   float64
	CoherenceRelFrac float64

	RadarDryMM         float64
	EscrowTTL          time.Duration
	NeighborMinCells   int
	NeighborMinDevices int
}

func DefaultConfig() Config {
	return Config{
		Alpha:  1.15,
		BetaMM: 2.0,

		MinPeers:         4,
		PeerMaxAge:       10 * time.Minute,
		WindowMaxDevices: 128,

		ZScale:     0.6745,
		MADFloorMM: 0.15,
		OutlierZ:   3.5,

		PeerRainMM:       2.0,
		CoherenceAbsMM:   1.0,
		CoherenceRelFrac: 0.25,

		RadarDryMM:         0.5,
		EscrowTTL:          15 * time.Minute,
		NeighborMinCells:   2,
		NeighborMinDevices: 3,
	}
}

func (c Config) Validate() error {
	nonNeg := func(name string, v float64) error {
		if math.IsNaN(v) || math.IsInf(v, 0) || v < 0 {
			return fmt.Errorf("verifier: config %s must be finite and >= 0, got %v", name, v)
		}
		return nil
	}
	pos := func(name string, v float64) error {
		if math.IsNaN(v) || math.IsInf(v, 0) || v <= 0 {
			return fmt.Errorf("verifier: config %s must be finite and > 0, got %v", name, v)
		}
		return nil
	}
	for _, err := range []error{
		nonNeg("Alpha", c.Alpha),
		nonNeg("BetaMM", c.BetaMM),
		pos("ZScale", c.ZScale),
		pos("MADFloorMM", c.MADFloorMM),
		pos("OutlierZ", c.OutlierZ),
		nonNeg("PeerRainMM", c.PeerRainMM),
		nonNeg("CoherenceAbsMM", c.CoherenceAbsMM),
		nonNeg("CoherenceRelFrac", c.CoherenceRelFrac),
		nonNeg("RadarDryMM", c.RadarDryMM),
	} {
		if err != nil {
			return err
		}
	}
	switch {
	case c.MinPeers < 1:
		return fmt.Errorf("verifier: config MinPeers must be >= 1, got %d", c.MinPeers)
	case c.PeerMaxAge <= 0:
		return fmt.Errorf("verifier: config PeerMaxAge must be > 0, got %v", c.PeerMaxAge)
	case c.WindowMaxDevices < c.MinPeers+1:
		return fmt.Errorf("verifier: config WindowMaxDevices (%d) must be >= MinPeers+1 (%d), or the minimum can never be reached",
			c.WindowMaxDevices, c.MinPeers+1)
	case c.EscrowTTL <= 0:
		return fmt.Errorf("verifier: config EscrowTTL must be > 0, got %v", c.EscrowTTL)
	case c.NeighborMinCells < 1:
		return fmt.Errorf("verifier: config NeighborMinCells must be >= 1, got %d", c.NeighborMinCells)
	case c.NeighborMinDevices < 1:
		return fmt.Errorf("verifier: config NeighborMinDevices must be >= 1, got %d", c.NeighborMinDevices)
	}
	return nil
}
