# VarunaSetu Metrics, ML & Visual Intelligence Gap Analysis

## Existing Reusable Foundations
- `platform/accounting`, `platform/tanks`, `platform/wis`, `platform/uncertainty`, `platform/rainfall`, `platform/sensors`, `platform/quality`, `platform/allocation`, `platform/credits`, `platform/bank`, `platform/twin`.
- `ml/advisory.py` (4 baseline advisory functions).
- `dashboard/` (React + Vite + TypeScript + `h3-js` + `leaflet`).

## Identified Gaps Addressed in This Extension
1. **Centralized Water Metrics Engine (`platform/metrics`)**: Unifies Rainfall/Harvesting, Storage/Balance, Consumption/Reuse, Groundwater/Sustainability, and Verification metrics with explicit formulas, units, `DataClass` (`MEASURED | VERIFIED | ESTIMATED | FORECAST | SIMULATED | UNVERIFIED | STALE | UNAVAILABLE`), uncertainty, and strict `nil` (never silent `0`) on missing inputs.
2. **9-Module ML Subsystem (`ml/models.py` + `ml/test_models.py`)**: Adds Rainfall (1/3/6/12/24h), Demand (daily/weekly), Leakage/Anomaly, Sensor Health, Water Quality Anomaly (never certifies safety), Shortage Prediction, Rooftop Harvesting Prediction, Allocation Bridge, and Groundwater Trend (gated by minimum series length) with train/test split evaluation and drift monitoring.
3. **Database Durability (`migrations/008_metrics_and_ml.sql`)**: Tables for `water_metric_definitions`, `water_metric_observations`, `ml_model_registry`, `ml_model_evaluations`, `ml_forecasts`, `ml_anomaly_events`.
4. **Visual Intelligence (`dashboard/`)**: Interactive Water Balance Sankey (`SankeyDiagram.tsx`), Executive/Rainfall/Storage Analytics (`WaterIntelligence.tsx`), ML Intelligence (`MLIntelligence.tsx`), and Multi-Layer Geospatial Analytics (`GeospatialAnalytics.tsx`).
