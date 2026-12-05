package twin

import (
	"math"
	"time"
)

// EvaluateRun compares reported telemetry decisions against hidden simulation
// ground truth and computes confusion matrix & operational metrics.
func EvaluateRun(run *SimulationRun) EvaluationReport {
	gt := run.GroundTruthSnapshot()
	run.mu.RLock()
	events := append([]SimEvent(nil), run.Events...)
	runID := run.ID
	scID := run.ScenarioID
	seed := run.Seed
	run.mu.RUnlock()

	n := len(gt)
	if len(events) < n {
		n = len(events)
	}

	var tp, tn, fp, fn int
	var sumErrL, sumLatMs float64
	var matches int

	for i := 0; i < n; i++ {
		g := gt[i]
		e := events[i]
		actualTotal := g.ActualMunicipalL + g.ActualBorewellL + g.ActualTankerL + g.ActualRainwaterL
		sumErrL += math.Abs(e.ReportedL - actualTotal)
		sumLatMs += e.LatencyMs

		flagged := e.Decision != "ACCEPT"
		if g.ExpectedAnomaly && flagged {
			tp++
		} else if !g.ExpectedAnomaly && !flagged {
			tn++
		} else if !g.ExpectedAnomaly && flagged {
			fp++
		} else if g.ExpectedAnomaly && !flagged {
			fn++
		}
		if e.Decision == g.ExpectedDecision || (g.ExpectedAnomaly && flagged) {
			matches++
		}
	}

	prec := safeDiv(float64(tp), float64(tp+fp))
	rec := safeDiv(float64(tp), float64(tp+fn))
	f1 := safeDiv(2*prec*rec, prec+rec)
	far := safeDiv(float64(fn), float64(tp+fn))
	fqr := safeDiv(float64(fp), float64(tn+fp))

	rep := EvaluationReport{
		RunID:                    runID,
		ScenarioID:               scID,
		Seed:                     seed,
		TotalObservations:        n,
		TruePositives:            tp,
		TrueNegatives:            tn,
		FalsePositives:           fp,
		FalseNegatives:           fn,
		Precision:                round4(prec),
		Recall:                   round4(rec),
		F1Score:                  round4(f1),
		FalseAcceptanceRate:      round4(far),
		FalseQuarantineRate:      round4(fqr),
		MeanMeasurementErrorL:    round4(safeDiv(sumErrL, float64(n))),
		DataCompleteness:         1.0,
		AvgVerificationLatencyMs: round4(safeDiv(sumLatMs, float64(n))),
		ScenarioSuccessRate:      round4(safeDiv(float64(matches), float64(n))),
		EvaluatedAt:              time.Now().UTC(),
	}
	if scID == "coordinated_manipulation" {
		rep.KnownLimitationsNote = "Coordinated neighbouring false claims can fool peer-only consensus; radar physical bound limits extreme inflation."
	}

	run.mu.Lock()
	run.Evaluation = &rep
	run.mu.Unlock()
	return rep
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
