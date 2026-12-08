package verifier

import (
	"fmt"
	"sync/atomic"
	"testing"
)

func benchFixture(b *testing.B, cells, devices int) (*Verifier, [][]Reading) {
	b.Helper()
	v := newVerifier(b)
	rs := make([][]Reading, cells)
	for c := range rs {
		for d := 0; d < devices; d++ {
			r := rd(fmt.Sprintf("c%d-d%d", c, d), fmt.Sprintf("cell-%d", c), t0, 4, 5)
			rs[c] = append(rs[c], r)
			v.Evaluate(r)
		}
	}
	got := v.Evaluate(rs[0][0])
	if got.State != StateAccept || got.Reason != ReasonRadarAndPeersAgree || got.PeerCount != devices-1 {
		b.Fatalf("fixture is not on the intended path: %+v", got)
	}
	return v, rs
}

func BenchmarkEvaluate(b *testing.B) {
	v, rs := benchFixture(b, 1, 32)
	readings := rs[0]
	b.ReportAllocs()
	b.ResetTimer()
	accepted := 0
	for i := 0; i < b.N; i++ {
		if v.Evaluate(readings[i%len(readings)]).State == StateAccept {
			accepted++
		}
	}
	b.StopTimer()
	if accepted != b.N {
		b.Fatalf("accepted %d of %d", accepted, b.N)
	}
}

func BenchmarkEvaluateParallel(b *testing.B) {
	const devices = 32
	b.Run("same_cell", func(b *testing.B) {
		v, rs := benchFixture(b, 1, devices)
		readings := rs[0]
		var bad atomic.Int64
		b.ReportAllocs()
		b.ResetTimer()
		b.RunParallel(func(pb *testing.PB) {
			i, notAccepted := 0, int64(0)
			for pb.Next() {
				if v.Evaluate(readings[i%len(readings)]).State != StateAccept {
					notAccepted++
				}
				i++
			}
			bad.Add(notAccepted)
		})
		b.StopTimer()
		if bad.Load() != 0 {
			b.Fatalf("%d evaluations were not ACCEPT", bad.Load())
		}
	})
	b.Run("many_cells", func(b *testing.B) {
		const cells = 64
		v, rs := benchFixture(b, cells, devices)
		var next, bad atomic.Int64
		b.ReportAllocs()
		b.ResetTimer()
		b.RunParallel(func(pb *testing.PB) {
			readings := rs[int(next.Add(1))%cells]
			i, notAccepted := 0, int64(0)
			for pb.Next() {
				if v.Evaluate(readings[i%len(readings)]).State != StateAccept {
					notAccepted++
				}
				i++
			}
			bad.Add(notAccepted)
		})
		b.StopTimer()
		if bad.Load() != 0 {
			b.Fatalf("%d evaluations were not ACCEPT", bad.Load())
		}
	})
}
