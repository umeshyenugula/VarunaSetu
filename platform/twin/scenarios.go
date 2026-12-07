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
	{ID: "combined_monsoon_disruption", Name: "Combined: Monsoon & Supply Disruption", Category: "combined", Description: "Heavy rainfall combined with variable RWH performance, tanker dependence, and sensor outages.", Steps: 6, BaseRainMM: 24.0, MunicipalFactor: 0.4},
	{ID: "combined_stress_tanker_credits", Name: "Combined: City Stress + Tanker Discrepancy + Credits", Category: "combined", Description: "Municipal shortfall triggers tanker deliveries with discrepancy faults alongside RWH credit settlement.", Steps: 5, BaseRainMM: 12.0, MunicipalFactor: 0.3},
	{ID: "combined_flood_overflow_security", Name: "Combined: Flash Flood + Overflow + Sensor & Replay Attack", Category: "combined", Description: "Intense storm tests hydraulic overflow diversion while injecting sensor drift and coordinated tampering.", Steps: 5, BaseRainMM: 34.0, MunicipalFactor: 0.8},
	{ID: "combined_full_platform_e2e", Name: "Combined: Full-Stack Building-to-City E2E", Category: "combined", Description: "Exercises all 4 water sources, tank accounting, WIS scoring, Rainwater Bank allocation, credits, and ground truth.", Steps: 6, BaseRainMM: 20.0, MunicipalFactor: 0.45},
	{ID: "water_credit_issuance_transfer", Name: "Water Credit Issuance & Transfer", Category: "credits", Description: "Verified rainwater surplus earns water credits and transfers across participating buildings.", Steps: 4, BaseRainMM: 20.0, MunicipalFactor: 0.8},
	{ID: "coordinated_manipulation", Name: "Coordinated Telemetry Manipulation", Category: "adversarial", Description: "Neighbouring devices submit mutually consistent false claims to test spatial consensus limits.", Steps: 4, BaseRainMM: 0.1, MunicipalFactor: 1.0},
	// Preserved Phase 1 scenario IDs for backward compatibility
	{ID: "tanker_discrepancy", Name: "Tanker Delivery Discrepancy", Category: "integrity", Description: "Tanker claims exceed receiving meter and tank-level delta, generating evidence-based discrepancies.", Steps: 4, BaseRainMM: 0, MunicipalFactor: 0.6},
	{ID: "storage_reconciliation_failure", Name: "Storage Reconciliation Failure", Category: "accounting", Description: "Tank levels drop unexpectedly relative to recorded inflows and outflows.", Steps: 4, BaseRainMM: 0, MunicipalFactor: 1.0},
	{ID: "city_water_stress", Name: "City-Wide Water Stress", Category: "city", Description: "Widespread municipal reduction drives up tanker and borewell dependency and draws down storage.", Steps: 6, BaseRainMM: 0, MunicipalFactor: 0.35},
	// Additional Master Hardening scenarios (covering full 30-scenario matrix)
	{ID: "normal_monsoon_rainfall", Name: "Normal Monsoon Rainfall", Category: "weather", Description: "Steady monsoon rainfall across all cells with calibrated RWH capture.", Steps: 5, BaseRainMM: 16.0, MunicipalFactor: 1.0},
	{ID: "radar_outage", Name: "Radar Outage", Category: "weather", Description: "Independent radar feed unavailable; escrow and gauge corroboration handle ambiguity.", Steps: 4, BaseRainMM: 14.0, MunicipalFactor: 1.0},
	{ID: "radar_spoofing", Name: "Radar Spoofing Attempt", Category: "adversarial", Description: "Device claims wet radar while server-controlled reference rainfall is dry.", Steps: 4, BaseRainMM: 0.0, MunicipalFactor: 1.0},
	{ID: "abrupt_rainfall_onset", Name: "Abrupt Rainfall Onset", Category: "weather", Description: "Rapid storm onset tests early-reporter adaptive z-score relaxation.", Steps: 4, BaseRainMM: 22.0, MunicipalFactor: 1.0},
	{ID: "compromised_device", Name: "Compromised Device Key", Category: "security", Description: "Revoked or compromised device key attempts signed telemetry submission.", Steps: 3, BaseRainMM: 5.0, MunicipalFactor: 1.0},
	{ID: "sybil_enrollment", Name: "Sybil-Like Device Enrollment", Category: "adversarial", Description: "Single-owner cluster attempts spatial quorum without organizational diversity.", Steps: 4, BaseRainMM: 0.0, MunicipalFactor: 1.0},
	{ID: "stuck_sensor", Name: "Stuck Sensor Reading", Category: "sensors", Description: "Level/flow sensor reports identical non-zero values across consecutive windows.", Steps: 4, BaseRainMM: 2.0, MunicipalFactor: 1.0},
	{ID: "flow_meter_failure", Name: "Flow Meter Failure", Category: "sensors", Description: "Inlet flow meter drops out while tank storage continues changing.", Steps: 4, BaseRainMM: 0.0, MunicipalFactor: 0.8},
	{ID: "tank_leakage", Name: "Tank Leakage Investigation", Category: "accounting", Description: "Persistent unexplained residual triggers leakage investigation alert.", Steps: 5, BaseRainMM: 0.0, MunicipalFactor: 1.0},
	{ID: "consumption_spike", Name: "Consumption Spike", Category: "demand", Description: "Sudden occupancy/demand surge drains storage reserves.", Steps: 4, BaseRainMM: 0.0, MunicipalFactor: 0.9},
	{ID: "water_quality_violation", Name: "Water Quality Violation", Category: "quality", Description: "Elevated turbidity/pH blocks potable classification and credit issuance.", Steps: 4, BaseRainMM: 10.0, MunicipalFactor: 1.0},
	{ID: "pump_failure", Name: "Pump Failure", Category: "hydraulics", Description: "Borewell/transfer pump outage reduces inflow and shifts demand to storage.", Steps: 4, BaseRainMM: 0.0, MunicipalFactor: 0.4},
	{ID: "delayed_telemetry", Name: "Delayed Telemetry", Category: "resilience", Description: "Stale/delayed readings arrive outside freshness window.", Steps: 4, BaseRainMM: 8.0, MunicipalFactor: 1.0},
	{ID: "missing_data", Name: "Missing Boundary Data", Category: "accounting", Description: "Missing opening/closing tank levels gate WIS to INSUFFICIENT_DATA.", Steps: 3, BaseRainMM: 0.0, MunicipalFactor: 1.0},
	{ID: "invalid_calibration", Name: "Invalid Calibration", Category: "sensors", Description: "Expired meter calibration widens uncertainty and triggers provisional escrow.", Steps: 4, BaseRainMM: 6.0, MunicipalFactor: 1.0},
	{ID: "allocation_capacity_failure", Name: "Allocation Capacity Failure", Category: "allocation", Description: "Demand exceeds tanker and storage headroom, recording unmet demand.", Steps: 4, BaseRainMM: 0.0, MunicipalFactor: 0.2},
	{ID: "double_counting_attempt", Name: "Double-Counting Transfer Attempt", Category: "accounting", Description: "Internal tank-to-tank transfer attempts to register as new external inflow.", Steps: 3, BaseRainMM: 5.0, MunicipalFactor: 1.0},
	{ID: "credit_double_spending", Name: "Credit Double-Spending Attempt", Category: "credits", Description: "Duplicate evidence_ref and over-balance transfer are rejected by credit ledger.", Steps: 3, BaseRainMM: 12.0, MunicipalFactor: 1.0},
	{ID: "ledger_checkpoint_tampering", Name: "Ledger Checkpoint Tampering", Category: "security", Description: "Witness consistency check detects modified local ledger head hash.", Steps: 3, BaseRainMM: 5.0, MunicipalFactor: 1.0},
	{ID: "escrow_restart_recovery", Name: "Service Restart During Escrow", Category: "resilience", Description: "Durable pending escrow survives restart and resolves idempotently.", Steps: 4, BaseRainMM: 10.0, MunicipalFactor: 1.0},
	{ID: "concurrent_telemetry_ingestion", Name: "Concurrent Telemetry Ingestion", Category: "performance", Description: "Concurrent multi-device ingestion tests race safety and idempotency.", Steps: 4, BaseRainMM: 10.0, MunicipalFactor: 1.0},
}

func GetScenario(id string) (ScenarioSpec, bool) {
	for _, s := range ScenarioLibrary {
		if s.ID == id {
			return s, true
		}
	}
	return ScenarioSpec{}, false
}
