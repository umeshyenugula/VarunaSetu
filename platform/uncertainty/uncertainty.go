// Package uncertainty provides explicit measurement uncertainty representation
// and linear error propagation across rainfall, runoff, flow, tanks, and accounting.
package uncertainty

import "math"

type Measurement struct {
	Nominal           float64 `json:"nominal"`
	AbsError          float64 `json:"abs_error"`
	RelError          float64 `json:"rel_error"`
	Lower95           float64 `json:"lower_95"`
	Upper95           float64 `json:"upper_95"`
	Resolution        float64 `json:"resolution,omitempty"`
	CalibrationStatus string  `json:"calibration_status"`
	Unit              string  `json:"unit"`
}

func New(nominal, relError, absFloor float64, unit, calStatus string) Measurement {
	if relError < 0 {
		relError = 0
	}
	errVal := math.Max(absFloor, math.Abs(nominal)*relError)
	if calStatus == "CALIBRATION_EXPIRED" || calStatus == "CALIBRATION_REQUIRED" {
		errVal *= 2.0
	}
	lo := math.Max(0, nominal-1.96*errVal)
	hi := nominal + 1.96*errVal
	effRel := 0.0
	if nominal > 0 {
		effRel = errVal / nominal
	}
	return Measurement{
		Nominal:           round4(nominal),
		AbsError:          round4(errVal),
		RelError:          round4(effRel),
		Lower95:           round4(lo),
		Upper95:           round4(hi),
		CalibrationStatus: calStatus,
		Unit:              unit,
	}
}

func PropagateSum(unit string, items ...Measurement) Measurement {
	var nom, varSum float64
	for _, it := range items {
		nom += it.Nominal
		varSum += it.AbsError * it.AbsError
	}
	std := math.Sqrt(varSum)
	return Measurement{
		Nominal:           round4(nom),
		AbsError:          round4(std),
		RelError:          round4(safeDiv(std, math.Abs(nom))),
		Lower95:           round4(nom - 1.96*std),
		Upper95:           round4(nom + 1.96*std),
		CalibrationStatus: "PROPAGATED",
		Unit:              unit,
	}
}

func PropagateRunoff(rainMM Measurement, roofAreaM2, runoffCoeff, coeffErr float64) Measurement {
	nom := rainMM.Nominal * roofAreaM2 * runoffCoeff
	rel := math.Hypot(rainMM.RelError, safeDiv(coeffErr, runoffCoeff))
	return New(nom, rel, 0, "litres", rainMM.CalibrationStatus)
}

func safeDiv(a, b float64) float64 {
	if b == 0 {
		return 0
	}
	return a / b
}

func round4(v float64) float64 {
	return math.Round(v*10000) / 10000
}
