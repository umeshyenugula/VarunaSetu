package citysim

import (
	"math"
	"time"
)

type Storm struct {
	Name    string
	X0, Y0  float64
	VX, VY  float64
	SigmaM  float64
	PeakMMh float64
	Start   time.Duration
	End     time.Duration
	RampDur time.Duration
}

func (s Storm) centre(t time.Duration) (x, y float64) {
	dt := (t - s.Start).Seconds()
	return s.X0 + s.VX*dt, s.Y0 + s.VY*dt
}

func (s Storm) envelope(t time.Duration) float64 {
	if t < s.Start || t > s.End {
		return 0
	}
	ramp := s.RampDur
	if ramp <= 0 {
		ramp = 12 * time.Minute
	}
	up := float64(t-s.Start) / float64(ramp)
	down := float64(s.End-t) / float64(ramp)
	f := math.Min(1, math.Min(up, down))
	return 0.5 - 0.5*math.Cos(math.Pi*f)
}

func (s Storm) Rate(x, y float64, t time.Duration) float64 {
	e := s.envelope(t)
	if e == 0 {
		return 0
	}
	cx, cy := s.centre(t)
	d2 := (x-cx)*(x-cx) + (y-cy)*(y-cy)
	return s.PeakMMh * e * math.Exp(-d2/(2*s.SigmaM*s.SigmaM))
}

type RadarMode string

const (
	RadarDry   RadarMode = "dry"
	RadarLag   RadarMode = "lag"
	RadarScale RadarMode = "scale"
)

type RadarFault struct {
	Cells  map[string]bool
	From   time.Duration
	To     time.Duration
	Mode   RadarMode
	Lag    time.Duration
	Factor float64
}

func (f RadarFault) applies(cell string, t time.Duration) bool {
	if t < f.From || t >= f.To {
		return false
	}
	return f.Cells == nil || f.Cells[cell]
}

type Weather struct {
	Storms []Storm
	Faults []RadarFault
}

func (wx *Weather) Rate(x, y float64, t time.Duration) float64 {
	r := 0.0
	for _, s := range wx.Storms {
		r += s.Rate(x, y, t)
	}
	return r
}

func (wx *Weather) Depth(x, y float64, t, window time.Duration) float64 {
	const step = 30 * time.Second
	sum := 0.0
	n := 0
	for tt := t - window + step/2; tt < t; tt += step {
		sum += wx.Rate(x, y, tt)
		n++
	}
	if n == 0 {
		return 0
	}
	return sum / float64(n) * window.Hours()
}

func (wx *Weather) Radar(c *Cell, t, window time.Duration) float64 {
	return wx.radar(c, t, window, true)
}

func (wx *Weather) RadarClean(c *Cell, t, window time.Duration) float64 {
	return wx.radar(c, t, window, false)
}

func (wx *Weather) radar(c *Cell, t, window time.Duration, noisy bool) float64 {
	tt := t
	scale := 1.0
	for _, f := range wx.Faults {
		if !f.applies(c.ID, t) {
			continue
		}
		switch f.Mode {
		case RadarDry:
			return 0
		case RadarLag:
			tt = t - f.Lag
		case RadarScale:
			scale *= f.Factor
		}
	}
	sum := wx.Depth(c.X, c.Y, tt, window)
	n := 1.0
	v := sum / n * scale
	if noisy {
		v *= math.Exp(hashGauss(c.ID, int(t/window)) * 0.05)
	}
	if v < 0.05 {
		return 0
	}
	return v
}

func (wx *Weather) StormCentres(t time.Duration) []StormPos {
	var out []StormPos
	for _, s := range wx.Storms {
		if e := s.envelope(t); e > 0 {
			x, y := s.centre(t)
			out = append(out, StormPos{Name: s.Name, X: x, Y: y, SigmaM: s.SigmaM, Intensity: s.PeakMMh * e})
		}
	}
	return out
}

type StormPos struct {
	Name      string  `json:"name"`
	X         float64 `json:"x"`
	Y         float64 `json:"y"`
	SigmaM    float64 `json:"sigma"`
	Intensity float64 `json:"mmh"`
}
