package twin

type ScenarioSpec struct {
	ID              string  `json:"id"`
	Name            string  `json:"name"`
	Category        string  `json:"category"`
	Description     string  `json:"description"`
	Steps           int     `json:"steps"`
	BaseRainMM      float64 `json:"base_rain_mm"`
	MunicipalFactor float64 `json:"municipal_factor"`
}

var ScenarioLibrary = []ScenarioSpec{
	{ID: "municipal_interruption", Name: "Municipal Supply Interruption", Category: "supply", Description: "Municipal supply drops sharply; buildings shift to borewells and tankers while storage responds to demand.", Steps: 6, BaseRainMM: 0, MunicipalFactor: 0.2},
	{ID: "increased_tanker_dependency", Name: "Increased Tanker Dependency", Category: "supply", Description: "Sustained municipal shortfall drives higher tanker reliance and lowers Water Independence Scores.", Steps: 5, BaseRainMM: 0, MunicipalFactor: 0.35},
	{ID: "rwh_underperformance", Name: "Rainwater Harvesting Underperformance", Category: "rwh", Description: "Rainfall occurs but measured roof collection falls below calibrated runoff expectations.", Steps: 4, BaseRainMM: 18.0, MunicipalFactor: 1.0},
	{ID: "high_rainfall_overflow", Name: "High Rainfall & Storage Overflow", Category: "overflow", Description: "Heavy storm fills rooftop tanks and triggers hydraulic overflow diversion checks.", Steps: 4, BaseRainMM: 32.0, MunicipalFactor: 1.0},
	{ID: "isolated_cloudburst", Name: "Localized Flash Rainfall", Category: "weather", Description: "Localised heavy rainfall hits a single cell; tests that genuine isolated events are not blindly rejected.", Steps: 4, BaseRainMM: 0.2, MunicipalFactor: 1.0},
	{ID: "borewell_extraction_pressure", Name: "Borewell Extraction Pressure", Category: "groundwater", Description: "Heavy groundwater pumping under declining aquifer assumptions lowers WIS sustainability.", Steps: 5, BaseRainMM: 0, MunicipalFactor: 0.25},
	{ID: "sensor_failure", Name: "Sensor Drift & Measurement Failure", Category: "sensors", Description: "Injects sensor drift, missing readings, and calibration warnings.", Steps: 5, BaseRainMM: 0, MunicipalFactor: 1.0},
	{ID: "network_outage_recovery", Name: "Invalid Signatures & Replay Recovery", Category: "resilience", Description: "Tests connectivity buffering, invalid signature quarantine, and replay protection.", Steps: 5, BaseRainMM: 4.0, MunicipalFactor: 1.0},
	{ID: "building_water_shortage", Name: "Building-Level Water Shortage", Category: "shortage", Description: "High demand depletes building storage, triggering shortage alerts and tanker matching.", Steps: 5, BaseRainMM: 0, MunicipalFactor: 0.15},
	{ID: "neighbourhood_surplus_distribution", Name: "Neighbourhood Surplus Distribution", Category: "bank", Description: "Buildings with verified rainwater surplus share water with deficit neighbours via Rainwater Bank.", Steps: 4, BaseRainMM: 22.0, MunicipalFactor: 0.6},
	{ID: "tanker_dispatch_optimization", Name: "Tanker Dispatch Optimization", Category: "allocation", Description: "Multi-supplier, capacity-constrained tanker routing across ward demand nodes.", Steps: 4, BaseRainMM: 0, MunicipalFactor: 0.3},
	{ID: "combined_monsoon_disruption", Name: "Combined Monsoon & Supply Disruption", Category: "combined", Description: "Heavy rainfall combined with variable RWH performance, tanker dependence, and sensor outages.", Steps: 6, BaseRainMM: 24.0, MunicipalFactor: 0.4},
	{ID: "water_credit_issuance_transfer", Name: "Water Credit Issuance & Transfer", Category: "credits", Description: "Verified rainwater surplus earns water credits and transfers across participating buildings.", Steps: 4, BaseRainMM: 20.0, MunicipalFactor: 0.8},
	{ID: "coordinated_manipulation", Name: "Coordinated Telemetry Manipulation", Category: "adversarial", Description: "Neighbouring devices submit mutually consistent false claims to test spatial consensus limits.", Steps: 4, BaseRainMM: 0.1, MunicipalFactor: 1.0},
	// Preserved Phase 1 scenario IDs for backward compatibility
	{ID: "tanker_discrepancy", Name: "Tanker Delivery Discrepancy", Category: "integrity", Description: "Tanker claims exceed receiving meter and tank-level delta, generating evidence-based discrepancies.", Steps: 4, BaseRainMM: 0, MunicipalFactor: 0.6},
	{ID: "storage_reconciliation_failure", Name: "Storage Reconciliation Failure", Category: "accounting", Description: "Tank levels drop unexpectedly relative to recorded inflows and outflows.", Steps: 4, BaseRainMM: 0, MunicipalFactor: 1.0},
	{ID: "city_water_stress", Name: "City-Wide Water Stress", Category: "city", Description: "Widespread municipal reduction drives up tanker and borewell dependency and draws down storage.", Steps: 6, BaseRainMM: 0, MunicipalFactor: 0.35},
}

func GetScenario(id string) (ScenarioSpec, bool) {
	for _, s := range ScenarioLibrary {
		if s.ID == id {
			return s, true
		}
	}
	return ScenarioSpec{}, false
}
