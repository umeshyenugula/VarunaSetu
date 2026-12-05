// Package tanks implements multi-tank storage management and geometry-aware
// level-to-volume calibration (rectangular, vertical/horizontal cylindrical,
// and custom piecewise-linear calibration tables).
package tanks

import (
	"errors"
	"fmt"
	"math"
	"sort"
	"time"
)

type Category string

const (
	CategoryUnderground Category = "underground"
	CategoryOverhead    Category = "overhead"
	CategoryRainwater   Category = "rainwater"
	CategoryOther       Category = "other"
)

type GeometryType string

const (
	GeometryRectangular           GeometryType = "rectangular"
	GeometryCylindricalVertical   GeometryType = "cylindrical_vertical"
	GeometryCylindricalHorizontal GeometryType = "cylindrical_horizontal"
	GeometryCustomTable           GeometryType = "custom_table"
)

type CalibrationPoint struct {
	LevelM       float64 `json:"level_m"`
	VolumeLitres float64 `json:"volume_litres"`
}

type Tank struct {
	ID               string             `json:"id"`
	BuildingID       string             `json:"building_id"`
	OrganisationID   string             `json:"organisation_id"`
	Name             string             `json:"name"`
	Category         Category           `json:"category"`
	GeometryType     GeometryType       `json:"geometry_type"`
	CapacityLitres   float64            `json:"capacity_litres"`
	LengthM          *float64           `json:"length_m,omitempty"`
	WidthM           *float64           `json:"width_m,omitempty"`
	HeightM          *float64           `json:"height_m,omitempty"`
	RadiusM          *float64           `json:"radius_m,omitempty"`
	CalibrationTable []CalibrationPoint `json:"calibration_table,omitempty"`
	SensorDeviceID   string             `json:"sensor_device_id,omitempty"`
	Active           bool               `json:"active"`
	ArchivedAt       *time.Time         `json:"archived_at,omitempty"`
	CreatedAt        time.Time          `json:"created_at"`
	UpdatedAt        time.Time          `json:"updated_at"`
}

type LevelReading struct {
	ID                 string    `json:"id"`
	TankID             string    `json:"tank_id"`
	BuildingID         string    `json:"building_id"`
	DeviceID           string    `json:"device_id,omitempty"`
	LevelM             float64   `json:"level_m"`
	VolumeLitres       float64   `json:"volume_litres"`
	OverflowLitres     float64   `json:"overflow_litres"`
	ReadingTime        time.Time `json:"reading_time"`
	VerificationState  string    `json:"verification_state"`
	CalibrationVersion string    `json:"calibration_version"`
	IsSimulated        bool      `json:"is_simulated"`
	CreatedAt          time.Time `json:"created_at"`
}

func (t *Tank) Validate() error {
	if t.BuildingID == "" {
		return errors.New("building_id is required")
	}
	if t.Name == "" {
		return errors.New("tank name is required")
	}
	if t.CapacityLitres <= 0 {
		return errors.New("capacity_litres must be positive")
	}
	switch t.Category {
	case CategoryUnderground, CategoryOverhead, CategoryRainwater, CategoryOther:
	default:
		return fmt.Errorf("invalid tank category %q", t.Category)
	}
	switch t.GeometryType {
	case GeometryRectangular:
		if t.LengthM == nil || t.WidthM == nil || t.HeightM == nil || *t.LengthM <= 0 || *t.WidthM <= 0 || *t.HeightM <= 0 {
			return errors.New("rectangular tank requires positive length_m, width_m, and height_m")
		}
	case GeometryCylindricalVertical:
		if t.RadiusM == nil || t.HeightM == nil || *t.RadiusM <= 0 || *t.HeightM <= 0 {
			return errors.New("cylindrical_vertical tank requires positive radius_m and height_m")
		}
	case GeometryCylindricalHorizontal:
		if t.RadiusM == nil || t.LengthM == nil || *t.RadiusM <= 0 || *t.LengthM <= 0 {
			return errors.New("cylindrical_horizontal tank requires positive radius_m and length_m")
		}
	case GeometryCustomTable:
		if len(t.CalibrationTable) < 2 {
			return errors.New("custom_table tank requires at least 2 calibration points")
		}
	default:
		return fmt.Errorf("invalid geometry_type %q", t.GeometryType)
	}
	return nil
}

// LevelToVolumeLitres computes calibrated tank volume from sensor height (in metres)
// using the tank's physical geometry or custom calibration table.
// Overflow beyond tank height/capacity is returned separately in overflowLitres.
func (t *Tank) LevelToVolumeLitres(levelM float64) (volumeLitres float64, overflowLitres float64, err error) {
	if levelM < 0 || math.IsNaN(levelM) || math.IsInf(levelM, 0) {
		return 0, 0, errors.New("level_m must be finite and non-negative")
	}
	if err := t.Validate(); err != nil {
		return 0, 0, err
	}

	var volM3 float64
	switch t.GeometryType {
	case GeometryRectangular:
		h := math.Min(levelM, *t.HeightM)
		volM3 = h * (*t.LengthM) * (*t.WidthM)
		if levelM > *t.HeightM {
			overflowLitres = (levelM - *t.HeightM) * (*t.LengthM) * (*t.WidthM) * 1000.0
		}
	case GeometryCylindricalVertical:
		h := math.Min(levelM, *t.HeightM)
		area := math.Pi * (*t.RadiusM) * (*t.RadiusM)
		volM3 = area * h
		if levelM > *t.HeightM {
			overflowLitres = area * (levelM - *t.HeightM) * 1000.0
		}
	case GeometryCylindricalHorizontal:
		r := *t.RadiusM
		maxH := 2 * r
		h := math.Min(levelM, maxH)
		// Circular segment area: R^2 * acos((R-h)/R) - (R-h)*sqrt(2Rh - h^2)
		cosArg := math.Max(-1, math.Min(1, (r-h)/r))
		radicand := math.Max(0, 2*r*h-h*h)
		segArea := r*r*math.Acos(cosArg) - (r-h)*math.Sqrt(radicand)
		volM3 = segArea * (*t.LengthM)
	case GeometryCustomTable:
		pts := append([]CalibrationPoint(nil), t.CalibrationTable...)
		sort.Slice(pts, func(i, j int) bool { return pts[i].LevelM < pts[j].LevelM })
		if levelM <= pts[0].LevelM {
			return round4(pts[0].VolumeLitres), 0, nil
		}
		last := pts[len(pts)-1]
		if levelM >= last.LevelM {
			return round4(math.Min(last.VolumeLitres, t.CapacityLitres)), 0, nil
		}
		for i := 0; i < len(pts)-1; i++ {
			if levelM >= pts[i].LevelM && levelM <= pts[i+1].LevelM {
				span := pts[i+1].LevelM - pts[i].LevelM
				if span <= 0 {
					return round4(pts[i].VolumeLitres), 0, nil
				}
				frac := (levelM - pts[i].LevelM) / span
				interp := pts[i].VolumeLitres + frac*(pts[i+1].VolumeLitres-pts[i].VolumeLitres)
				return round4(math.Min(interp, t.CapacityLitres)), 0, nil
			}
		}
	}

	volL := volM3 * 1000.0
	if volL > t.CapacityLitres {
		overflowLitres += volL - t.CapacityLitres
		volL = t.CapacityLitres
	}
	return round4(volL), round4(overflowLitres), nil
}

func round4(v float64) float64 {
	return math.Round(v*10000) / 10000
}
