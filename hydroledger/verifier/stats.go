package verifier

import (
	"math"
	"slices"
)

func medianSorted(s []float64) float64 {
	n := len(s)
	if n%2 == 1 {
		return s[n/2]
	}
	return s[n/2-1]/2 + s[n/2]/2
}

type peerStats struct {
	median float64
	mad    float64
	spread float64
}

func computeStats(peers, dev []float64) (peerStats, []float64) {
	slices.Sort(peers)
	m := medianSorted(peers)
	dev = dev[:0]
	for _, x := range peers {
		dev = append(dev, math.Abs(x-m))
	}
	slices.Sort(dev)
	return peerStats{
		median: m,
		mad:    medianSorted(dev),
		spread: peers[len(peers)-1] - peers[0],
	}, dev
}

func finite(x float64) bool { return !math.IsNaN(x) && !math.IsInf(x, 0) }

type scratch struct{ a, b []float64 }
