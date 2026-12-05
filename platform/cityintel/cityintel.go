// Package cityintel aggregates building-level verified water accounts and
// sensor health into privacy-safe H3 geographical summaries.
package cityintel

import (
	"fmt"
	"math"
	"sort"
	"time"

	h3 "github.com/uber/h3-go/v4"

	"hydroledger-prototype/platform/accounting"
	"hydroledger-prototype/platform/buildings"
)

type BuildingContribution struct {
	Building        buildings.Building
	Account         *accounting.WaterAccount
	TotalStorageL   float64
	TotalCapacityL  float64
	HealthyDevices  int
	TotalDevices    int
	ExpectedRWHL    float64
	IsReporting     bool
}

type H3CellAggregate struct {
	H3Index              string    `json:"h3_index"`
	Resolution           int       `json:"resolution"`
	PeriodStart          time.Time `json:"period_start"`
	PeriodEnd            time.Time `json:"period_end"`
	RegisteredBuildings  int       `json:"registered_buildings"`
	ReportingBuildings   int       `json:"reporting_buildings"`
	DataCompleteness     float64   `json:"data_completeness"`
	MunicipalLitres      float64   `json:"municipal_litres"`
	BorewellLitres       float64   `json:"borewell_litres"`
	TankerLitres         float64   `json:"tanker_litres"`
	RainwaterLitres      float64   `json:"rainwater_litres"`
	TotalInflowLitres    float64   `json:"total_inflow_litres"`
	MunicipalShare       float64   `json:"municipal_share"`
	BorewellShare        float64   `json:"borewell_share"`
	TankerShare          float64   `json:"tanker_share"`
	RainwaterShare       float64   `json:"rainwater_share"`
	ConsumptionLitres    float64   `json:"consumption_litres"`
	UnexplainedDiffL     float64   `json:"unexplained_diff_litres"`
	StorageRiskScore     float64   `json:"storage_risk_score"`
	RWHPerformanceRatio  float64   `json:"rwh_performance_ratio"`
	HealthyDevices       int       `json:"healthy_devices"`
	TotalDevices         int       `json:"total_devices"`
	CoverageLimitation   string    `json:"coverage_limitation"`
}

type CityOverview struct {
	PeriodStart          time.Time         `json:"period_start"`
	PeriodEnd            time.Time         `json:"period_end"`
	RegisteredBuildings  int               `json:"registered_buildings"`
	ReportingBuildings   int               `json:"reporting_buildings"`
	DataCompleteness     float64           `json:"data_completeness"`
	MunicipalLitres      float64           `json:"municipal_litres"`
	BorewellLitres       float64           `json:"borewell_litres"`
	TankerLitres         float64           `json:"tanker_litres"`
	RainwaterLitres      float64           `json:"rainwater_litres"`
	TotalInflowLitres    float64           `json:"total_inflow_litres"`
	ConsumptionLitres    float64           `json:"consumption_litres"`
	AggregateStorageL    float64           `json:"aggregate_storage_litres"`
	BuildingsReviewReq   int               `json:"buildings_requiring_review"`
	ActiveDevices        int               `json:"active_devices"`
	HealthyDevices       int               `json:"healthy_devices"`
	CoverageLimitation   string            `json:"coverage_limitation"`
	Cells                []H3CellAggregate `json:"cells"`
}

func AggregateByH3(items []BuildingContribution, resolution int, periodStart, periodEnd time.Time) CityOverview {
	if resolution <= 0 || resolution > 15 {
		resolution = 9
	}
	byCell := make(map[string]*H3CellAggregate)
	var overview CityOverview
	overview.PeriodStart = periodStart.UTC()
	overview.PeriodEnd = periodEnd.UTC()

	storageByCell := make(map[string]float64)
	capByCell := make(map[string]float64)
	expectedRWHByCell := make(map[string]float64)

	for _, it := range items {
		if it.Building.ArchivedAt != nil {
			continue
		}
		overview.RegisteredBuildings++
		overview.ActiveDevices += it.TotalDevices
		overview.HealthyDevices += it.HealthyDevices
		overview.AggregateStorageL += it.TotalStorageL

		cellKey := parentCell(it.Building.H3Index, resolution)
		if cellKey == "" {
			cellKey = "unassigned"
		}
		agg, ok := byCell[cellKey]
		if !ok {
			agg = &H3CellAggregate{
				H3Index:     cellKey,
				Resolution:  resolution,
				PeriodStart: overview.PeriodStart,
				PeriodEnd:   overview.PeriodEnd,
			}
			byCell[cellKey] = agg
		}
		agg.RegisteredBuildings++
		agg.TotalDevices += it.TotalDevices
		agg.HealthyDevices += it.HealthyDevices
		storageByCell[cellKey] += it.TotalStorageL
		capByCell[cellKey] += it.TotalCapacityL
		expectedRWHByCell[cellKey] += it.ExpectedRWHL

		if it.IsReporting && it.Account != nil {
			overview.ReportingBuildings++
			agg.ReportingBuildings++
			agg.MunicipalLitres += it.Account.MunicipalInflowLitres
			agg.BorewellLitres += it.Account.BorewellInflowLitres
			agg.TankerLitres += it.Account.TankerInflowLitres
			agg.RainwaterLitres += it.Account.RainwaterInflowLitres
			agg.TotalInflowLitres += it.Account.TotalInflowLitres
			agg.ConsumptionLitres += it.Account.ConsumptionLitres
			agg.UnexplainedDiffL += it.Account.UnexplainedDiffLitres

			overview.MunicipalLitres += it.Account.MunicipalInflowLitres
			overview.BorewellLitres += it.Account.BorewellInflowLitres
			overview.TankerLitres += it.Account.TankerInflowLitres
			overview.RainwaterLitres += it.Account.RainwaterInflowLitres
			overview.TotalInflowLitres += it.Account.TotalInflowLitres
			overview.ConsumptionLitres += it.Account.ConsumptionLitres
			if it.Account.Status == accounting.StatusReviewRequired {
				overview.BuildingsReviewReq++
			}
		}
	}

	cellKeys := make([]string, 0, len(byCell))
	for k := range byCell {
		cellKeys = append(cellKeys, k)
	}
	sort.Strings(cellKeys)

	for _, k := range cellKeys {
		agg := byCell[k]
		if agg.RegisteredBuildings > 0 {
			agg.DataCompleteness = round4(float64(agg.ReportingBuildings) / float64(agg.RegisteredBuildings))
		}
		if agg.TotalInflowLitres > 0 {
			agg.MunicipalShare = round4(agg.MunicipalLitres / agg.TotalInflowLitres)
			agg.BorewellShare = round4(agg.BorewellLitres / agg.TotalInflowLitres)
			agg.TankerShare = round4(agg.TankerLitres / agg.TotalInflowLitres)
			agg.RainwaterShare = round4(agg.RainwaterLitres / agg.TotalInflowLitres)
		}
		if capByCell[k] > 0 {
			fillRatio := storageByCell[k] / capByCell[k]
			agg.StorageRiskScore = round4(math.Max(0, 1.0-fillRatio))
		}
		if expectedRWHByCell[k] > 0 {
			agg.RWHPerformanceRatio = round4(agg.RainwaterLitres / expectedRWHByCell[k])
		}
		agg.CoverageLimitation = coverageNote(agg.ReportingBuildings, agg.RegisteredBuildings)
		overview.Cells = append(overview.Cells, *agg)
	}

	if overview.RegisteredBuildings > 0 {
		overview.DataCompleteness = round4(float64(overview.ReportingBuildings) / float64(overview.RegisteredBuildings))
	}
	overview.CoverageLimitation = coverageNote(overview.ReportingBuildings, overview.RegisteredBuildings)
	return overview
}

func coverageNote(reporting, registered int) string {
	if registered == 0 {
		return "No registered buildings in scope; city-wide conclusions cannot be drawn."
	}
	if reporting < registered {
		return fmt.Sprintf("Sample covers %d of %d registered buildings; do not extrapolate to unmonitored city stock.", reporting, registered)
	}
	return fmt.Sprintf("Full reporting across %d registered participating buildings only; reflects participating buildings, not unmonitored city stock.", registered)
}

func parentCell(cellID string, res int) string {
	if cellID == "" {
		return ""
	}
	c := h3.CellFromString(cellID)
	if !c.IsValid() {
		return cellID
	}
	if c.Resolution() == res {
		return cellID
	}
	if c.Resolution() > res {
		p, err := c.Parent(res)
		if err == nil {
			return p.String()
		}
	}
	return cellID
}

func round4(v float64) float64 {
	return math.Round(v*10000) / 10000
}
