package verifier

import (
	"math"
	"strings"
	"sync"
	"time"
)

type observation struct {
	device  string
	ts      time.Time
	depthMM float64
}

type escrow struct {
	device  string
	ts      time.Time
	radarOK bool
}

type cell struct {
	id      string
	mu      sync.Mutex
	obs     []observation
	escrows []escrow
}

type Verifier struct {
	cfg Config

	cellsMu sync.RWMutex
	cells   map[string]*cell

	nbMu      sync.RWMutex
	neighbors map[string][]string

	sweepMu sync.Mutex

	scratch sync.Pool
}

func New(cfg Config) (*Verifier, error) {
	if err := cfg.Validate(); err != nil {
		return nil, err
	}
	v := &Verifier{
		cfg:       cfg,
		cells:     make(map[string]*cell),
		neighbors: make(map[string][]string),
	}
	v.scratch.New = func() any { return new(scratch) }
	return v, nil
}

func (v *Verifier) Config() Config { return v.cfg }

func (v *Verifier) lookupCell(id string) *cell {
	v.cellsMu.RLock()
	c := v.cells[id]
	v.cellsMu.RUnlock()
	return c
}

func (v *Verifier) cellFor(id string) *cell {
	if c := v.lookupCell(id); c != nil {
		return c
	}
	v.cellsMu.Lock()
	defer v.cellsMu.Unlock()
	c, ok := v.cells[id]
	if !ok {
		c = &cell{id: strings.Clone(id)}
		v.cells[c.id] = c
	}
	return c
}

func quarantine(reason Reason) Decision {
	return Decision{State: StateQuarantine, Reason: reason}
}

func validReading(r *Reading) bool {
	switch {
	case r.DeviceID == "", r.CellID == "":
		return false
	case r.Timestamp.IsZero():
		return false
	case !finite(r.ClaimedLitres) || r.ClaimedLitres < 0:
		return false
	case !finite(r.RoofAreaM2) || r.RoofAreaM2 <= 0:
		return false
	case !(r.RunoffCoeff > 0 && r.RunoffCoeff <= 1):
		return false
	case !finite(r.StoredLitres) || r.StoredLitres < 0:
		return false
	case !finite(r.CapacityLitres) || r.CapacityLitres < 0:
		return false
	case !finite(r.RadarMM) || r.RadarMM < 0:
		return false
	}
	return true
}

func (v *Verifier) Evaluate(r Reading) Decision {
	if !validReading(&r) {
		return quarantine(ReasonInvalidInput)
	}
	cfg := &v.cfg
	rObs := r.ClaimedLitres / (r.RoofAreaM2 * r.RunoffCoeff)
	rMax := cfg.Alpha*r.RadarMM + cfg.BetaMM
	if !finite(rObs) || !finite(rMax) {
		return quarantine(ReasonInvalidInput)
	}
	d := Decision{RObsMM: rObs, RMaxMM: rMax}

	if r.StoredLitres > r.CapacityLitres || r.ClaimedLitres > r.CapacityLitres-r.StoredLitres {
		d.State, d.Reason = StateQuarantine, ReasonCapacityExceeded
		return d
	}

	r.Timestamp = r.Timestamp.Round(0)

	c := v.cellFor(r.CellID)
	sc := v.scratch.Get().(*scratch)
	c.mu.Lock()
	d = v.classify(c, &r, d, sc)
	c.record(&r, rObs, cfg.WindowMaxDevices)
	if r.RadarMM > cfg.RadarDryMM && len(c.escrows) > 0 {
		c.corroborateByRadar(r.Timestamp, cfg.EscrowTTL)
	}
	if d.State == StateProvisionalEscrow {
		c.escrows = append(c.escrows, escrow{device: strings.Clone(r.DeviceID), ts: r.Timestamp})
	}
	c.mu.Unlock()
	v.scratch.Put(sc)
	return d
}

func (v *Verifier) classify(c *cell, r *Reading, d Decision, sc *scratch) Decision {
	cfg := &v.cfg

	peers := sc.a[:0]
	for i := range c.obs {
		o := &c.obs[i]
		if o.device == r.DeviceID || r.Timestamp.Sub(o.ts) > cfg.PeerMaxAge {
			continue
		}
		peers = append(peers, o.depthMM)
	}
	sc.a = peers
	d.PeerCount = len(peers)

	if len(peers) < cfg.MinPeers {
		if d.RObsMM <= d.RMaxMM {
			d.State, d.Reason = StateAccept, ReasonRadarPhysicsFallback
		} else {
			d.State, d.Reason = StateQuarantine, ReasonInsufficientPeersReview
		}
		return d
	}

	st, dev := computeStats(peers, sc.b)
	sc.b = dev
	d.PeerMedianMM, d.PeerMADMM = st.median, st.mad
	d.ZScore = cfg.ZScale * math.Abs(d.RObsMM-st.median) / (st.mad + cfg.MADFloorMM)

	positiveOutlier := d.ZScore > cfg.OutlierZ && d.RObsMM > st.median
	radarDry := r.RadarMM <= cfg.RadarDryMM
	peersRain := st.median >= cfg.PeerRainMM
	peersCoherent := st.spread <= math.Max(cfg.CoherenceAbsMM, cfg.CoherenceRelFrac*st.median)

	switch {
	case positiveOutlier:
		d.State, d.Reason = StateQuarantine, ReasonSpatialPeerOutlier
	case radarDry && peersRain && peersCoherent:
		d.State, d.Reason = StateProvisionalEscrow, ReasonRadarPeerConflictEscrow
	case d.RObsMM > d.RMaxMM:
		d.State, d.Reason = StateQuarantine, ReasonPhysicalBoundExceeded
	default:
		d.State, d.Reason = StateAccept, ReasonRadarAndPeersAgree
	}
	return d
}

func (c *cell) record(r *Reading, depth float64, maxDevices int) {
	for i := range c.obs {
		if c.obs[i].device == r.DeviceID {
			if !r.Timestamp.Before(c.obs[i].ts) {
				c.obs[i].ts, c.obs[i].depthMM = r.Timestamp, depth
			}
			return
		}
	}
	o := observation{device: strings.Clone(r.DeviceID), ts: r.Timestamp, depthMM: depth}
	if len(c.obs) < maxDevices {
		c.obs = append(c.obs, o)
		return
	}
	oldest := 0
	for i := 1; i < len(c.obs); i++ {
		if c.obs[i].ts.Before(c.obs[oldest].ts) {
			oldest = i
		}
	}
	if r.Timestamp.Before(c.obs[oldest].ts) {
		return
	}
	c.obs[oldest] = o
}
