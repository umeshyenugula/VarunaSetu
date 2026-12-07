package sensors

import "math"

type Diagnosis struct {
	AnomalyDetected bool     `json:"anomaly_detected"`
	ReasonCodes     []string `json:"reason_codes"`
	Recommended     HealthStatus `json:"recommended_status"`
}

// DiagnoseSeries checks a chronological slice of sensor values for stuck
// readings, sudden jumps, out-of-range values, and impossible rates of change.
func DiagnoseSeries(values []float64, minVal, maxVal, maxStepDelta float64, calExpired bool) Diagnosis {
	var reasons []string
	status := HealthHealthy

	if calExpired {
		reasons = append(reasons, "CALIBRATION_EXPIRED")
		status = HealthCalibrationRequired
	}
	if len(values) == 0 {
		reasons = append(reasons, "MISSING_TELEMETRY")
		return Diagnosis{AnomalyDetected: true, ReasonCodes: reasons, Recommended: HealthOffline}
	}

	for _, v := range values {
		if math.IsNaN(v) || math.IsInf(v, 0) || v < minVal || (maxVal > minVal && v > maxVal) {
			reasons = append(reasons, "OUT_OF_RANGE")
			status = HealthDegraded
			break
		}
	}

	if maxStepDelta > 0 {
		for i := 1; i < len(values); i++ {
			if math.Abs(values[i]-values[i-1]) > maxStepDelta {
				reasons = append(reasons, "SUDDEN_JUMP_OR_IMPOSSIBLE_RATE")
				status = HealthDegraded
				break
			}
		}
	}

	if len(values) >= 4 {
		allSame := true
		for i := 1; i < len(values); i++ {
			if math.Abs(values[i]-values[0]) > 1e-6 {
				allSame = false
				break
			}
		}
		if allSame && values[0] > 0 {
			reasons = append(reasons, "STUCK_SENSOR_READING")
			status = HealthDegraded
		}
	}

	if len(reasons) == 0 {
		return Diagnosis{AnomalyDetected: false, ReasonCodes: []string{"SENSOR_NOMINAL"}, Recommended: HealthHealthy}
	}
	return Diagnosis{AnomalyDetected: true, ReasonCodes: reasons, Recommended: status}
}
