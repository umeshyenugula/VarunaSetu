# Validation Methodology & Ground Truth Evaluator (`platform/twin/evaluator.go`)

Every simulation run maintains two strictly isolated channels:
1. **Ground Truth (`GroundTruthRecord`)**: Actual municipal, borewell, tanker, rainwater, tank level, consumption, rainfall, and fault labels. Restricted to `platform_admin` and `auditor` roles (`GET /api/v1/simulation/ground-truth`).
2. **Reported Telemetry (`SimEvent`)**: What devices and sources report to the verification and accounting pipeline.

`EvaluateRun` computes:
- Confusion matrix: `TruePositives`, `TrueNegatives`, `FalsePositives`, `FalseNegatives`
- `Precision`, `Recall`, `F1Score`
- `FalseAcceptanceRate` (FAR), `FalseQuarantineRate` (FQR)
- `MeanMeasurementErrorLitres`, `DataCompleteness`, `AvgVerificationLatencyMs`, `ScenarioSuccessRate`.
