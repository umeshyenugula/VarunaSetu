// Package buildings implements the VarunaSetu Building Registry with
// category validation, H3 spatial indexing, non-destructive archiving, and
// privacy-safe public projections.
package buildings

import (
	"errors"
	"fmt"
	"time"

	"hydroledger-prototype/hydroledger/verifier/spatial"
)

type Category string

const (
	CategoryResidentialApartment  Category = "residential_apartment"
	CategoryIndividualResidential Category = "individual_residential"
	CategoryCommercial            Category = "commercial"
	CategoryEducational           Category = "educational"
	CategoryIndustrial            Category = "industrial"
	CategoryGovernment            Category = "government"
	CategoryOther                 Category = "other"
)

var validCategories = map[Category]bool{
	CategoryResidentialApartment:  true,
	CategoryIndividualResidential: true,
	CategoryCommercial:            true,
	CategoryEducational:           true,
	CategoryIndustrial:            true,
	CategoryGovernment:            true,
	CategoryOther:                 true,
}

func IsValidCategory(c Category) bool {
	return validCategories[c]
}

type Building struct {
	ID              string     `json:"id"`
	ExternalID      string     `json:"external_id"`
	OrganisationID  string     `json:"organisation_id"`
	Name            string     `json:"name"`
	Category        Category   `json:"category"`
	Address         string     `json:"address,omitempty"`
	Latitude        *float64   `json:"latitude,omitempty"`
	Longitude       *float64   `json:"longitude,omitempty"`
	H3Index         string     `json:"h3_index"`
	RoofAreaM2      float64    `json:"roof_area_m2"`
	RoofSurfaceType string     `json:"roof_surface_type"`
	RunoffCoeff     float64    `json:"runoff_coeff"`
	CapacityLitres  float64    `json:"capacity_litres"`
	ReservedLitres  float64    `json:"reserved_litres"`
	UnitsCount      *int       `json:"units_count,omitempty"`
	OccupancyCount  *int       `json:"occupancy_count,omitempty"`
	ArchivedAt      *time.Time `json:"archived_at,omitempty"`
	CreatedAt       time.Time  `json:"created_at"`
	UpdatedAt       time.Time  `json:"updated_at"`
}

// PublicBuildingView redacts exact coordinates, street address, and occupancy
// metadata so city-level or unauthorized viewers cannot inspect private details.
type PublicBuildingView struct {
	ID             string     `json:"id"`
	ExternalID     string     `json:"external_id"`
	Name           string     `json:"name"`
	Category       Category   `json:"category"`
	H3Index        string     `json:"h3_index"`
	RoofAreaM2     float64    `json:"roof_area_m2"`
	CapacityLitres float64    `json:"capacity_litres"`
	ArchivedAt     *time.Time `json:"archived_at,omitempty"`
}

func (b Building) PublicView() PublicBuildingView {
	return PublicBuildingView{
		ID:             b.ID,
		ExternalID:     b.ExternalID,
		Name:           b.Name,
		Category:       b.Category,
		H3Index:        b.H3Index,
		RoofAreaM2:     b.RoofAreaM2,
		CapacityLitres: b.CapacityLitres,
		ArchivedAt:     b.ArchivedAt,
	}
}

func (b *Building) ValidateAndNormalize() error {
	if b.ExternalID == "" {
		return errors.New("external_id is required")
	}
	if b.Name == "" {
		b.Name = b.ExternalID
	}
	if b.Category == "" {
		b.Category = CategoryOther
	}
	if !IsValidCategory(b.Category) {
		return fmt.Errorf("invalid building category %q", b.Category)
	}
	if b.RoofAreaM2 < 0 {
		return errors.New("roof_area_m2 cannot be negative")
	}
	if b.RunoffCoeff < 0 || b.RunoffCoeff > 1 {
		return errors.New("runoff_coeff must be in [0, 1]")
	}
	if b.RunoffCoeff == 0 && b.RoofAreaM2 > 0 {
		b.RunoffCoeff = 0.85
	}
	if b.CapacityLitres < 0 {
		return errors.New("capacity_litres cannot be negative")
	}
	if b.UnitsCount != nil && *b.UnitsCount < 0 {
		return errors.New("units_count cannot be negative")
	}
	if b.OccupancyCount != nil && *b.OccupancyCount < 0 {
		return errors.New("occupancy_count cannot be negative")
	}
	if b.Latitude != nil && b.Longitude != nil {
		if *b.Latitude < -90 || *b.Latitude > 90 || *b.Longitude < -180 || *b.Longitude > 180 {
			return errors.New("invalid latitude/longitude")
		}
		if b.H3Index == "" {
			cell, err := spatial.CellAt(*b.Latitude, *b.Longitude, spatial.DefaultResolution)
			if err != nil {
				return fmt.Errorf("compute h3_index: %w", err)
			}
			b.H3Index = cell
		}
	}
	if b.H3Index != "" {
		if err := spatial.ValidateCell(b.H3Index); err != nil {
			return fmt.Errorf("invalid h3_index: %w", err)
		}
	}
	return nil
}
