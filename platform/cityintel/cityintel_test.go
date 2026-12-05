package cityintel

import (
	"testing"
	"time"

	"hydroledger-prototype/hydroledger/verifier/spatial"
	"hydroledger-prototype/platform/accounting"
	"hydroledger-prototype/platform/buildings"
)

func TestAggregateByH3(t *testing.T) {
	cell, _ := spatial.CellAt(17.4435, 78.3772, 9)
	now := time.Now().UTC()
	items := []BuildingContribution{
		{
			Building: buildings.Building{ID: "b1", H3Index: cell, CapacityLitres: 10000},
			Account: &accounting.WaterAccount{
				MunicipalInflowLitres: 2000,
				RainwaterInflowLitres: 500,
				TotalInflowLitres:     2500,
				ConsumptionLitres:     2000,
				Status:                accounting.StatusComplete,
			},
			TotalStorageL:  6000,
			TotalCapacityL: 10000,
			HealthyDevices: 2,
			TotalDevices:   2,
			IsReporting:    true,
		},
		{
			Building:       buildings.Building{ID: "b2", H3Index: cell, CapacityLitres: 10000},
			TotalCapacityL: 10000,
			TotalDevices:   1,
			IsReporting:    false,
		},
	}

	ov := AggregateByH3(items, 9, now.Add(-24*time.Hour), now)
	if ov.RegisteredBuildings != 2 || ov.ReportingBuildings != 1 {
		t.Fatalf("unexpected counts: %+v", ov)
	}
	if ov.DataCompleteness != 0.5 {
		t.Fatalf("expected completeness 0.5, got %.2f", ov.DataCompleteness)
	}
	if len(ov.Cells) != 1 || ov.Cells[0].MunicipalShare != 0.8 {
		t.Fatalf("unexpected cell aggregate: %+v", ov.Cells)
	}
}
