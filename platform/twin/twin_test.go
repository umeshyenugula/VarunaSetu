package twin

import "testing"

func TestSimulationRunAndGroundTruthEvaluator(t *testing.T) {
	sc, ok := GetScenario("tanker_discrepancy")
	if !ok {
		t.Fatal("missing tanker_discrepancy scenario")
	}
	run, err := NewSimulationRun("run-1", sc, 42, 2.0)
	if err != nil {
		t.Fatal(err)
	}
	run.Start()
	for i := 0; i < sc.Steps; i++ {
		run.Step()
	}
	if run.Status != StatusCompleted {
		t.Fatalf("expected COMPLETED, got %s", run.Status)
	}
	rep := EvaluateRun(run)
	if rep.TotalObservations == 0 {
		t.Fatal("expected observations > 0")
	}
	if rep.TruePositives == 0 {
		t.Fatalf("expected tanker discrepancy anomalies detected (TP > 0), got %+v", rep)
	}
}
