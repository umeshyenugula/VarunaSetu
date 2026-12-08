package metrics

import (
	"math"
	"time"
)

const EngineVersion = "metrics-v1.0"

type DataClass string

const (
	ClassMeasured    DataClass = "MEASURED"
	ClassVerified    DataClass = "VERIFIED"
	ClassEstimated   DataClass = "ESTIMATED"
	ClassForecast    DataClass = "FORECAST"
	ClassSimulated   DataClass = "SIMULATED"
	ClassUnverified  DataClass = "UNVERIFIED"
	ClassStale       DataClass = "STALE"
	ClassUnavailable DataClass = "UNAVAILABLE"
)

type Definition struct {
	MetricID          string `json:"metric_id"`
	Domain            string `json:"domain"`
	Formula           string `json:"formula"`
	Unit              string `json:"unit"`
	MissingDataPolicy string `json:"missing_data_policy"`
	Version           string `json:"version"`
}

type MetricValue struct {
	MetricID           string    `json:"metric_id"`
	Domain             string    `json:"domain"`
	Formula            string    `json:"formula"`
	Unit               string    `json:"unit"`
	SourceMeasurements []string  `json:"source_measurements"`
	Period             string    `json:"period"`
	Value              *float64  `json:"value"`
	DataClass          DataClass `json:"data_class"`
	Confidence         float64   `json:"confidence"`
	Uncertainty        *float64  `json:"uncertainty,omitempty"`
	MissingDataPolicy  string    `json:"missing_data_policy"`
	Version            string    `json:"version"`
	ComputedAt         time.Time `json:"computed_at"`
	Provenance         string    `json:"provenance"`
}

type BuildingMetricInput struct {
	BuildingID           string
	Period               string
	RainfallMM           *float64
	ReferenceRainfallMM  *float64
	RoofAreaM2           *float64
	RunoffCoeff          *float64
	ActualRWHLitres      *float64
	CurrentStorageLitres *float64
	MaxCapacityLitres    *float64
	MunicipalLitres      *float64
	BorewellLitres       *float64
	TankerLitres         *float64
	ConsumptionLitres    *float64
	OverflowLitres       *float64
	ConfirmedLossLitres  *float64
	UnexplainedDiffL     *float64
	OccupancyCount       *int
	GroundwaterLevelM    *float64
	RechargePitInletL    *float64
	VerifiedVolumeL      float64
	EscrowedVolumeL      float64
	QuarantinedVolumeL   float64
	AcceptedCount        int
	TotalCount           int
	DataCompleteness     float64
	IsSimulated          bool
}

var Catalog = []Definition{
	{MetricID: "rainfall_mm", Domain: "rainfall_harvesting", Formula: "observed_rainfall_mm", Unit: "mm", MissingDataPolicy: "return_null_unavailable", Version: EngineVersion},
	{MetricID: "rooftop_collection_potential_l", Domain: "rainfall_harvesting", Formula: "rainfall_mm * roof_area_m2 * runoff_coeff", Unit: "litres", MissingDataPolicy: "return_null_if_any_input_missing", Version: EngineVersion},
	{MetricID: "actual_collected_rwh_l", Domain: "rainfall_harvesting", Formula: "sum(accepted_rwh_collection_litres)", Unit: "litres", MissingDataPolicy: "return_null_unavailable", Version: EngineVersion},
	{MetricID: "harvesting_efficiency", Domain: "rainfall_harvesting", Formula: "actual_collected_rwh_l / rooftop_collection_potential_l", Unit: "ratio", MissingDataPolicy: "return_null_if_potential_zero_or_missing", Version: EngineVersion},
	{MetricID: "storage_utilization_ratio", Domain: "storage_balance", Formula: "current_storage_l / max_capacity_l", Unit: "ratio", MissingDataPolicy: "return_null_if_missing_capacity", Version: EngineVersion},
	{MetricID: "days_of_supply", Domain: "storage_balance", Formula: "current_storage_l / daily_consumption_l", Unit: "days", MissingDataPolicy: "return_null_if_zero_or_missing_demand", Version: EngineVersion},
	{MetricID: "per_capita_consumption_lpcd", Domain: "consumption_reuse", Formula: "daily_consumption_l / occupancy_count", Unit: "L/person/day", MissingDataPolicy: "return_null_when_occupancy_unknown", Version: EngineVersion},
	{MetricID: "rainwater_dependency_ratio", Domain: "consumption_reuse", Formula: "actual_collected_rwh_l / total_inflow_l", Unit: "ratio", MissingDataPolicy: "return_null_if_zero_inflow", Version: EngineVersion},
	{MetricID: "unaccounted_water_l", Domain: "consumption_reuse", Formula: "unexplained_diff_litres", Unit: "litres", MissingDataPolicy: "return_null_if_unreconciled", Version: EngineVersion},
	{MetricID: "groundwater_dependency_ratio", Domain: "groundwater", Formula: "borewell_litres / total_inflow_l", Unit: "ratio", MissingDataPolicy: "return_null_if_zero_inflow", Version: EngineVersion},
	{MetricID: "groundwater_level_m", Domain: "groundwater", Formula: "observed_depth_to_water_m", Unit: "metres", MissingDataPolicy: "return_null_unavailable", Version: EngineVersion},
	{MetricID: "verification_acceptance_rate", Domain: "verification", Formula: "accepted_count / total_count", Unit: "ratio", MissingDataPolicy: "return_null_if_no_readings", Version: EngineVersion},
	{MetricID: "verified_water_fraction", Domain: "verification", Formula: "verified_volume_l / (verified_volume_l + escrowed_volume_l + quarantined_volume_l)", Unit: "ratio", MissingDataPolicy: "return_null_if_zero_volume", Version: EngineVersion},
}

func ComputeBuildingMetrics(in BuildingMetricInput, now time.Time) []MetricValue {
	if in.Period == "" {
		in.Period = "daily"
	}
	baseClass := ClassMeasured
	prov := "building_telemetry_and_accounting"
	if in.IsSimulated {
		baseClass = ClassSimulated
		prov = "simulated_digital_twin"
	}

	out := make([]MetricValue, 0, 16)
	add := func(id, domain, formula, unit, policy string, srcs []string, val *float64, cls DataClass, conf float64, unc *float64) {
		if val == nil {
			cls = ClassUnavailable
			conf = 0
		}
		out = append(out, MetricValue{
			MetricID:           id,
			Domain:             domain,
			Formula:            formula,
			Unit:               unit,
			SourceMeasurements: srcs,
			Period:             in.Period,
			Value:              val,
			DataClass:          cls,
			Confidence:         round4(conf),
			Uncertainty:        unc,
			MissingDataPolicy:  policy,
			Version:            EngineVersion,
			ComputedAt:         now.UTC(),
			Provenance:         prov,
		})
	}

	add("rainfall_mm", "rainfall_harvesting", "observed_rainfall_mm", "mm", "return_null_unavailable",
		[]string{"rainfall_observations"}, ptrRound(in.RainfallMM), baseClass, in.DataCompleteness, nil)

	var potPtr *float64
	if in.RainfallMM != nil && in.RoofAreaM2 != nil && in.RunoffCoeff != nil {
		v := (*in.RainfallMM) * (*in.RoofAreaM2) * (*in.RunoffCoeff)
		potPtr = ptrVal(v)
	}
	add("rooftop_collection_potential_l", "rainfall_harvesting", "rainfall_mm * roof_area_m2 * runoff_coeff", "litres", "return_null_if_any_input_missing",
		[]string{"rainfall_mm", "roof_area_m2", "runoff_coeff"}, potPtr, ClassEstimated, in.DataCompleteness*0.9, nil)

	rwhClass := baseClass
	if !in.IsSimulated && in.VerifiedVolumeL > 0 {
		rwhClass = ClassVerified
	}
	add("actual_collected_rwh_l", "rainfall_harvesting", "sum(accepted_rwh_collection_litres)", "litres", "return_null_unavailable",
		[]string{"source_measurements:rainwater"}, ptrRound(in.ActualRWHLitres), rwhClass, in.DataCompleteness, nil)

	var effPtr *float64
	if in.ActualRWHLitres != nil && potPtr != nil && *potPtr > 0 {
		effPtr = ptrVal((*in.ActualRWHLitres) / (*potPtr))
	}
	add("harvesting_efficiency", "rainfall_harvesting", "actual_collected_rwh_l / rooftop_collection_potential_l", "ratio", "return_null_if_potential_zero_or_missing",
		[]string{"actual_collected_rwh_l", "rooftop_collection_potential_l"}, effPtr, ClassEstimated, in.DataCompleteness*0.85, nil)

	var storUtil *float64
	if in.CurrentStorageLitres != nil && in.MaxCapacityLitres != nil && *in.MaxCapacityLitres > 0 {
		storUtil = ptrVal((*in.CurrentStorageLitres) / (*in.MaxCapacityLitres))
	}
	add("storage_utilization_ratio", "storage_balance", "current_storage_l / max_capacity_l", "ratio", "return_null_if_missing_capacity",
		[]string{"tank_level_readings", "tanks"}, storUtil, baseClass, in.DataCompleteness, nil)

	var daysSup *float64
	if in.CurrentStorageLitres != nil && in.ConsumptionLitres != nil && *in.ConsumptionLitres > 0 {
		daysSup = ptrVal((*in.CurrentStorageLitres) / (*in.ConsumptionLitres))
	}
	add("days_of_supply", "storage_balance", "current_storage_l / daily_consumption_l", "days", "return_null_if_zero_or_missing_demand",
		[]string{"tank_level_readings", "consumption_readings"}, daysSup, ClassEstimated, in.DataCompleteness*0.9, nil)

	var lpcd *float64
	if in.ConsumptionLitres != nil && in.OccupancyCount != nil && *in.OccupancyCount > 0 {
		lpcd = ptrVal((*in.ConsumptionLitres) / float64(*in.OccupancyCount))
	}
	add("per_capita_consumption_lpcd", "consumption_reuse", "daily_consumption_l / occupancy_count", "L/person/day", "return_null_when_occupancy_unknown",
		[]string{"consumption_readings", "building.occupancy_count"}, lpcd, baseClass, in.DataCompleteness, nil)

	var totIn float64
	var hasIn bool
	for _, p := range []*float64{in.MunicipalLitres, in.BorewellLitres, in.TankerLitres, in.ActualRWHLitres} {
		if p != nil {
			totIn += *p
			hasIn = true
		}
	}
	var rwhDep, gwDep *float64
	if hasIn && totIn > 0 {
		if in.ActualRWHLitres != nil {
			rwhDep = ptrVal((*in.ActualRWHLitres) / totIn)
		}
		if in.BorewellLitres != nil {
			gwDep = ptrVal((*in.BorewellLitres) / totIn)
		}
	}
	add("rainwater_dependency_ratio", "consumption_reuse", "actual_collected_rwh_l / total_inflow_l", "ratio", "return_null_if_zero_inflow",
		[]string{"source_measurements"}, rwhDep, baseClass, in.DataCompleteness, nil)
	add("unaccounted_water_l", "consumption_reuse", "unexplained_diff_litres", "litres", "return_null_if_unreconciled",
		[]string{"water_accounts"}, ptrRound(in.UnexplainedDiffL), ClassEstimated, in.DataCompleteness, nil)
	add("groundwater_dependency_ratio", "groundwater", "borewell_litres / total_inflow_l", "ratio", "return_null_if_zero_inflow",
		[]string{"source_measurements:borewell"}, gwDep, baseClass, in.DataCompleteness, nil)
	add("groundwater_level_m", "groundwater", "observed_depth_to_water_m", "metres", "return_null_unavailable",
		[]string{"groundwater_observations"}, ptrRound(in.GroundwaterLevelM), baseClass, in.DataCompleteness, nil)

	var accRate *float64
	if in.TotalCount > 0 {
		accRate = ptrVal(float64(in.AcceptedCount) / float64(in.TotalCount))
	}
	add("verification_acceptance_rate", "verification", "accepted_count / total_count", "ratio", "return_null_if_no_readings",
		[]string{"verification_decision"}, accRate, ClassVerified, 1.0, nil)

	var verFrac *float64
	totVol := in.VerifiedVolumeL + in.EscrowedVolumeL + in.QuarantinedVolumeL
	if totVol > 0 {
		verFrac = ptrVal(in.VerifiedVolumeL / totVol)
	}
	add("verified_water_fraction", "verification", "verified_volume_l / total_submitted_volume_l", "ratio", "return_null_if_zero_volume",
		[]string{"verification_decision", "source_measurements"}, verFrac, ClassVerified, 1.0, nil)

	return out
}

func ptrVal(v float64) *float64 {
	if math.IsNaN(v) || math.IsInf(v, 0) {
		return nil
	}
	r := round4(v)
	return &r
}

func ptrRound(p *float64) *float64 {
	if p == nil {
		return nil
	}
	return ptrVal(*p)
}

func round4(v float64) float64 {
	return math.Round(v*10000) / 10000
}
