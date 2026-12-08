package spatial

import (
	"errors"
	"fmt"
	"math"
	"sort"

	h3 "github.com/uber/h3-go/v4"
)

const (
	MinResolution = 0
	MaxResolution = 15

	DefaultResolution = 9

	DefaultK = 1

	MaxK = 10
)

var (
	ErrInvalidLatitude = errors.New("spatial: latitude must be finite and in [-90, 90]")

	ErrInvalidLongitude = errors.New("spatial: longitude must be finite and in [-180, 180]")

	ErrInvalidResolution = errors.New("spatial: H3 resolution must be in [0, 15]")

	ErrInvalidK = errors.New("spatial: k must be in [0, 10]")

	ErrInvalidCell = errors.New("spatial: invalid canonical H3 cell id")

	ErrNilIndexer = errors.New("spatial: nil indexer")

	ErrNilNeighborSetter = errors.New("spatial: nil neighbor setter")
)

type Config struct {
	Resolution int
	K          int
}

func DefaultConfig() Config {
	return Config{Resolution: DefaultResolution, K: DefaultK}
}

func (c Config) Validate() error {
	if err := validateResolution(c.Resolution); err != nil {
		return err
	}
	if err := validateK(c.K); err != nil {
		return err
	}
	return nil
}

type Indexer struct {
	resolution int
	k          int
}

func New(cfg Config) (*Indexer, error) {
	if err := cfg.Validate(); err != nil {
		return nil, err
	}
	return &Indexer{resolution: cfg.Resolution, k: cfg.K}, nil
}

func (ix *Indexer) Resolution() int { return ix.resolution }

func (ix *Indexer) K() int { return ix.k }

func CellAt(lat, lng float64, resolution int) (string, error) {
	if err := validateLatLng(lat, lng); err != nil {
		return "", err
	}
	if err := validateResolution(resolution); err != nil {
		return "", err
	}
	c, err := h3.LatLngToCell(h3.NewLatLng(lat, lng), resolution)
	if err != nil {
		return "", fmt.Errorf("spatial: lat/lng to cell: %w", err)
	}
	return c.String(), nil
}

func (ix *Indexer) Cell(lat, lng float64) (string, error) {
	return CellAt(lat, lng, ix.resolution)
}

func (ix *Indexer) Neighbors(lat, lng float64) (cell string, neighbors []string, err error) {
	cell, err = ix.Cell(lat, lng)
	if err != nil {
		return "", nil, err
	}
	neighbors, err = NeighborsOf(cell, ix.k)
	if err != nil {
		return "", nil, err
	}
	return cell, neighbors, nil
}

func NeighborsOf(cellID string, k int) ([]string, error) {
	if err := ValidateCell(cellID); err != nil {
		return nil, err
	}
	if err := validateK(k); err != nil {
		return nil, err
	}
	if k == 0 {
		return []string{}, nil
	}

	centre := h3.CellFromString(cellID)
	disk, err := centre.GridDisk(k)
	if err != nil {
		return nil, fmt.Errorf("spatial: H3 grid disk: %w", err)
	}

	out := make([]string, 0, len(disk)-1)
	for _, c := range disk {
		id := c.String()
		if id != cellID {
			out = append(out, id)
		}
	}
	sort.Strings(out)
	return out, nil
}

func (ix *Indexer) NeighborsOf(cellID string) ([]string, error) {
	return NeighborsOf(cellID, ix.k)
}

func ValidateCell(cellID string) error {
	if cellID == "" {
		return ErrInvalidCell
	}
	c := h3.CellFromString(cellID)
	if !c.IsValid() || c.String() != cellID {
		return ErrInvalidCell
	}
	return nil
}

type NeighborSetter interface {
	SetNeighbors(cellID string, neighbors []string)
}

type Adapter struct {
	indexer *Indexer
}

func NewAdapter(ix *Indexer) (*Adapter, error) {
	if ix == nil {
		return nil, ErrNilIndexer
	}
	return &Adapter{indexer: ix}, nil
}

func (a *Adapter) SetNeighborsForCoordinate(setter NeighborSetter, lat, lng float64) (string, error) {
	if setter == nil {
		return "", ErrNilNeighborSetter
	}
	cell, neighbors, err := a.indexer.Neighbors(lat, lng)
	if err != nil {
		return "", err
	}
	setter.SetNeighbors(cell, neighbors)
	return cell, nil
}

func (a *Adapter) SetNeighborsForCell(setter NeighborSetter, cellID string) error {
	if setter == nil {
		return ErrNilNeighborSetter
	}
	neighbors, err := a.indexer.NeighborsOf(cellID)
	if err != nil {
		return err
	}
	setter.SetNeighbors(cellID, neighbors)
	return nil
}

func validateLatLng(lat, lng float64) error {
	if math.IsNaN(lat) || math.IsInf(lat, 0) || lat < -90 || lat > 90 {
		return fmt.Errorf("%w: got %v", ErrInvalidLatitude, lat)
	}
	if math.IsNaN(lng) || math.IsInf(lng, 0) || lng < -180 || lng > 180 {
		return fmt.Errorf("%w: got %v", ErrInvalidLongitude, lng)
	}
	return nil
}

func validateResolution(resolution int) error {
	if resolution < MinResolution || resolution > MaxResolution {
		return fmt.Errorf("%w: got %d", ErrInvalidResolution, resolution)
	}
	return nil
}

func validateK(k int) error {
	if k < 0 || k > MaxK {
		return fmt.Errorf("%w: got %d", ErrInvalidK, k)
	}
	return nil
}
