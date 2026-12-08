package verifier

import (
	"cmp"
	"slices"
	"time"
)

func (v *Verifier) SetNeighbors(cellID string, neighbors []string) {
	if cellID == "" {
		return
	}
	out := make([]string, 0, len(neighbors))
	for _, n := range neighbors {
		if n == "" || n == cellID || slices.Contains(out, n) {
			continue
		}
		out = append(out, n)
	}
	v.nbMu.Lock()
	if len(out) == 0 {
		delete(v.neighbors, cellID)
	} else {
		v.neighbors[cellID] = out
	}
	v.nbMu.Unlock()
}

func (v *Verifier) PendingEscrows() int {
	n := 0
	for _, c := range v.cellsSnapshot() {
		c.mu.Lock()
		n += len(c.escrows)
		c.mu.Unlock()
	}
	return n
}

func (v *Verifier) cellsSnapshot() []*cell {
	v.cellsMu.RLock()
	cs := make([]*cell, 0, len(v.cells))
	for _, c := range v.cells {
		cs = append(cs, c)
	}
	v.cellsMu.RUnlock()
	return cs
}

func (c *cell) corroborateByRadar(ts time.Time, ttl time.Duration) {
	for i := range c.escrows {
		e := &c.escrows[i]
		if e.radarOK {
			continue
		}
		if d := ts.Sub(e.ts); d > 0 && d <= ttl {
			e.radarOK = true
		}
	}
}

func (v *Verifier) ResolveEscrows(now time.Time) []Resolution {
	now = now.Round(0)
	v.sweepMu.Lock()
	defer v.sweepMu.Unlock()

	var out []Resolution
	for _, c := range v.cellsSnapshot() {
		c.mu.Lock()
		pending := len(c.escrows)
		c.mu.Unlock()
		if pending == 0 {
			continue
		}

		nbOK := v.neighborsCorroborate(c.id, now)

		c.mu.Lock()
		kept := c.escrows[:0]
		for _, e := range c.escrows {
			if e.ts.After(now) {
				kept = append(kept, e)
				continue
			}
			res := Resolution{DeviceID: e.device, CellID: c.id, ReadingTimestamp: e.ts, ResolvedAt: now}
			switch {
			case e.radarOK, now.Sub(e.ts) <= v.cfg.EscrowTTL && nbOK:
				res.State, res.Reason = StateAccept, ReasonEscrowCorroborated
			case now.Sub(e.ts) > v.cfg.EscrowTTL:
				res.State, res.Reason = StateQuarantine, ReasonEscrowExpired
			default:
				kept = append(kept, e)
				continue
			}
			out = append(out, res)
		}
		clear(c.escrows[len(kept):])
		c.escrows = kept
		c.mu.Unlock()
	}

	slices.SortFunc(out, func(a, b Resolution) int {
		return cmp.Or(
			cmp.Compare(a.CellID, b.CellID),
			a.ReadingTimestamp.Compare(b.ReadingTimestamp),
			cmp.Compare(a.DeviceID, b.DeviceID),
		)
	})
	return out
}

func (v *Verifier) neighborsCorroborate(cellID string, now time.Time) bool {
	cfg := &v.cfg
	v.nbMu.RLock()
	ns := v.neighbors[cellID]
	v.nbMu.RUnlock()
	if len(ns) < cfg.NeighborMinCells {
		return false
	}

	sc := v.scratch.Get().(*scratch)
	defer v.scratch.Put(sc)

	qualifying := 0
	for _, id := range ns {
		c := v.lookupCell(id)
		if c == nil {
			continue
		}
		vals := sc.a[:0]
		c.mu.Lock()
		for i := range c.obs {
			if now.Sub(c.obs[i].ts) <= cfg.PeerMaxAge {
				vals = append(vals, c.obs[i].depthMM)
			}
		}
		c.mu.Unlock()
		sc.a = vals
		if len(vals) < cfg.NeighborMinDevices {
			continue
		}
		slices.Sort(vals)
		if medianSorted(vals) >= cfg.PeerRainMM {
			qualifying++
			if qualifying >= cfg.NeighborMinCells {
				return true
			}
		}
	}
	return false
}
