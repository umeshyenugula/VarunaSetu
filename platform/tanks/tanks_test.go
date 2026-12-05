package tanks

import (
	"math"
	"testing"
)

func ptr(v float64) *float64 { return &v }

func TestRectangularTankCalibration(t *testing.T) {
	tk := Tank{
		BuildingID:     "b1",
		Name:           "UG Sump",
		Category:       CategoryUnderground,
		GeometryType:   GeometryRectangular,
		CapacityLitres: 20000,
		LengthM:        ptr(4),
		WidthM:         ptr(2.5),
		HeightM:        ptr(2),
	}
	vol, ovf, err := tk.LevelToVolumeLitres(1.0)
	if err != nil {
		t.Fatal(err)
	}
	if vol != 10000 || ovf != 0 {
		t.Fatalf("got vol=%.2f ovf=%.2f, want 10000/0", vol, ovf)
	}
}

func TestHorizontalCylinderIsNonlinear(t *testing.T) {
	tk := Tank{
		BuildingID:     "b1",
		Name:           "Horizontal Drum",
		Category:       CategoryOther,
		GeometryType:   GeometryCylindricalHorizontal,
		CapacityLitres: 15000,
		RadiusM:        ptr(1.0),
		LengthM:        ptr(4.0),
	}
	volHalf, _, err := tk.LevelToVolumeLitres(1.0) // exactly half-full (R=1m)
	if err != nil {
		t.Fatal(err)
	}
	volQuarter, _, err := tk.LevelToVolumeLitres(0.5) // quarter height is NOT half of half-volume
	if err != nil {
		t.Fatal(err)
	}
	if math.Abs(volQuarter-volHalf/2.0) < 100.0 {
		t.Fatalf("expected non-linear volume for horizontal cylinder, got quarter=%.2f half=%.2f", volQuarter, volHalf)
	}
}

func TestCustomCalibrationTable(t *testing.T) {
	tk := Tank{
		BuildingID:     "b1",
		Name:           "Irregular Cistern",
		Category:       CategoryRainwater,
		GeometryType:   GeometryCustomTable,
		CapacityLitres: 5000,
		CalibrationTable: []CalibrationPoint{
			{LevelM: 0, VolumeLitres: 0},
			{LevelM: 1, VolumeLitres: 1200},
			{LevelM: 2, VolumeLitres: 5000},
		},
	}
	vol, _, err := tk.LevelToVolumeLitres(1.5)
	if err != nil {
		t.Fatal(err)
	}
	if vol != 3100 {
		t.Fatalf("got %.2f, want 3100", vol)
	}
}
