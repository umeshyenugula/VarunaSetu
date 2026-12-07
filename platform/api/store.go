// Package api provides the versioned /api/v1 REST API, RBAC enforcement,
// and persistence store for the VarunaSetu Building-to-City platform.
package api

import (
	"crypto/rand"
	"database/sql"
	"encoding/hex"
	"fmt"
	"sync"
	"time"

	"hydroledger-prototype/ledger"
	"hydroledger-prototype/platform/accounting"
	"hydroledger-prototype/platform/allocation"
	"hydroledger-prototype/platform/auth"
	"hydroledger-prototype/platform/bank"
	"hydroledger-prototype/platform/buildings"
	"hydroledger-prototype/platform/credits"
	"hydroledger-prototype/platform/quality"
	"hydroledger-prototype/platform/rainfall"
	"hydroledger-prototype/platform/reputation"
	"hydroledger-prototype/platform/sensors"
	"hydroledger-prototype/platform/sources"
	"hydroledger-prototype/platform/tanks"
	"hydroledger-prototype/platform/twin"
	"hydroledger-prototype/platform/verification"
	"hydroledger-prototype/platform/wis"
	"hydroledger-prototype/platform/witness"
)

type Store struct {
	mu           sync.RWMutex
	DB           *sql.DB
	orgs         map[string]auth.Organisation
	memberships  map[string]auth.Membership
	apiKeys      map[string]auth.Membership // keyHash -> Membership
	buildings    map[string]buildings.Building
	sources      map[string]sources.WaterSource
	meters       map[string]sources.Meter
	calibrations map[string][]sources.MeterCalibration
	measurements []sources.SourceMeasurement
	deliveries   []sources.TankerDelivery
	tanks        map[string]tanks.Tank
	tankLevels   []tanks.LevelReading
	consumption  []ConsumptionRecord
	accounts     []accounting.WaterAccount
	evidence     []verification.EvidenceRecord
	devices      map[string]sensors.DeviceRecord
	health       map[string]sensors.DeviceHealth
	maintenance  []sensors.MaintenanceRecord
	simRuns      map[string]*twin.SimulationRun
	evaluations  map[string]twin.EvaluationReport
	activeRunID  string
	wisScores    map[string][]wis.ScoreResult
	wisWeights   wis.Weights
	allocNodes   map[string]allocation.Node
	allocEdges   []allocation.Edge
	allocPlans   map[string]allocation.Plan
	creditLedger *credits.Ledger
	bankParts       map[string]bank.Participant
	surplusOffers   []bank.SurplusOffer
	demandReqs      []bank.DemandRequest
	transfers       []bank.TransferConfirmation
	rainSvc         *rainfall.Service
	repReg          *reputation.Registry
	qualityReadings []quality.QualityReading
	auditLedger     *ledger.Ledger
	kmsSigner       witness.KMSSigner
	witness         witness.Witness
}

type ConsumptionRecord struct {
	ID                  string    `json:"id"`
	BuildingID          string    `json:"building_id"`
	OrganisationID      string    `json:"organisation_id,omitempty"`
	MeterID             string    `json:"meter_id,omitempty"`
	VolumeLitres        float64   `json:"volume_litres"`
	KnownOutflowLitres  float64   `json:"known_outflow_litres"`
	ConfirmedLossLitres float64   `json:"confirmed_loss_litres"`
	ReadingTime         time.Time `json:"reading_time"`
	MeasurementBoundary string    `json:"measurement_boundary"`
	VerificationState   string    `json:"verification_state"`
	IsSimulated         bool      `json:"is_simulated"`
	CreatedAt           time.Time `json:"created_at"`
}

func NewStore(db *sql.DB) *Store {
	signer, _ := witness.NewLocalDevSigner("local-dev-ed25519")
	return &Store{
		DB:           db,
		orgs:         make(map[string]auth.Organisation),
		memberships:  make(map[string]auth.Membership),
		apiKeys:      make(map[string]auth.Membership),
		buildings:    make(map[string]buildings.Building),
		sources:      make(map[string]sources.WaterSource),
		meters:       make(map[string]sources.Meter),
		calibrations: make(map[string][]sources.MeterCalibration),
		tanks:        make(map[string]tanks.Tank),
		devices:      make(map[string]sensors.DeviceRecord),
		health:       make(map[string]sensors.DeviceHealth),
		simRuns:      make(map[string]*twin.SimulationRun),
		evaluations:  make(map[string]twin.EvaluationReport),
		wisScores:    make(map[string][]wis.ScoreResult),
		wisWeights:   wis.DefaultWeights(),
		allocNodes:   make(map[string]allocation.Node),
		allocPlans:   make(map[string]allocation.Plan),
		creditLedger: credits.NewLedger(),
		bankParts:    make(map[string]bank.Participant),
		rainSvc:      rainfall.NewService(30 * time.Minute),
		repReg:       reputation.NewRegistry(),
		auditLedger:  ledger.New(),
		kmsSigner:    signer,
		witness:      witness.NewLocalDevWitness(),
	}
}

func newUUID() string {
	var b [16]byte
	_, _ = rand.Read(b[:])
	b[6] = (b[6] & 0x0f) | 0x40
	b[8] = (b[8] & 0x3f) | 0x80
	return fmt.Sprintf("%s-%s-%s-%s-%s",
		hex.EncodeToString(b[0:4]),
		hex.EncodeToString(b[4:6]),
		hex.EncodeToString(b[6:8]),
		hex.EncodeToString(b[8:10]),
		hex.EncodeToString(b[10:16]),
	)
}
