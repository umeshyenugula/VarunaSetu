// Package credits implements the Verifiable Water Credit Ledger, strictly
// separate from the telemetry verification audit ledger. It enforces
// evidence-backed issuance, double-spending prevention, append-only
// SHA-256 hash chaining, and explicit non-legal-instrument disclaimers.
package credits

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"math"
	"strings"
	"sync"
	"time"
)

const LegalDisclaimer = "Simulated water incentive points / municipal rebate units for decision-support only. Not legally recognized water rights, financial securities, or authorized water-trading instruments."

type TxType string

const (
	TxIssue    TxType = "ISSUE"
	TxFinalize TxType = "FINALIZE"
	TxTransfer TxType = "TRANSFER"
	TxRedeem   TxType = "REDEEM"
	TxReversal TxType = "REVERSAL"
	TxDispute  TxType = "DISPUTE"
)

type CreditState string

const (
	StateProvisional CreditState = "PROVISIONAL"
	StateFinalized   CreditState = "FINALIZED"
	StateReversed    CreditState = "REVERSED"
	StateDisputed    CreditState = "DISPUTED"
)

type Account struct {
	BuildingID          string    `json:"building_id"`
	OrganisationID      string    `json:"organisation_id,omitempty"`
	WardID              string    `json:"ward_id,omitempty"`
	ProvisionalBalance  float64   `json:"provisional_balance"`
	FinalizedBalance    float64   `json:"finalized_balance"`
	TotalIssued         float64   `json:"total_issued"`
	TotalTransferredOut float64   `json:"total_transferred_out"`
	TotalTransferredIn  float64   `json:"total_transferred_in"`
	TotalRedeemed       float64   `json:"total_redeemed"`
	UpdatedAt           time.Time `json:"updated_at"`
}

type Transaction struct {
	ID                   string      `json:"id"`
	Seq                  int64       `json:"seq"`
	TxType               TxType      `json:"tx_type"`
	SourceAccountID      string      `json:"source_account_id"`
	DestinationAccountID string      `json:"destination_account_id"`
	Quantity             float64     `json:"quantity"`
	Unit                 string      `json:"unit"`
	CreditState          CreditState `json:"credit_state"`
	EvidenceRef          string      `json:"evidence_ref"`
	Actor                string      `json:"actor"`
	AuthorizationRef     string      `json:"authorization_ref,omitempty"`
	ReversalOfTxID       string      `json:"reversal_of_tx_id,omitempty"`
	PrevHash             string      `json:"prev_hash"`
	TxHash               string      `json:"tx_hash"`
	IsSimulated          bool        `json:"is_simulated"`
	CreatedAt            time.Time   `json:"created_at"`
}

type IssueRequest struct {
	BuildingID          string
	OrganisationID      string
	WardID              string
	QuantityKL          float64 // 1 kL verified surplus/RWH = 1 kL_credit
	EvidenceRef         string
	VerificationState   string // ACCEPT | PROVISIONAL_ESCROW | QUARANTINE
	MeasurementBoundary string
	WaterQualityOK      bool
	Actor               string
	AuthorizationRef    string
	IsSimulated         bool
}

type Ledger struct {
	mu          sync.RWMutex
	accounts    map[string]*Account
	txs         []Transaction
	issuedRefs  map[string]bool
	reversedIDs map[string]bool
}

func NewLedger() *Ledger {
	return &Ledger{
		accounts:    make(map[string]*Account),
		issuedRefs:  make(map[string]bool),
		reversedIDs: make(map[string]bool),
	}
}

func (l *Ledger) getOrCreateAccountLocked(buildingID, orgID, wardID string, now time.Time) *Account {
	acc, ok := l.accounts[buildingID]
	if !ok {
		acc = &Account{
			BuildingID:     buildingID,
			OrganisationID: orgID,
			WardID:         wardID,
			UpdatedAt:      now.UTC(),
		}
		l.accounts[buildingID] = acc
	}
	return acc
}

func (l *Ledger) GetAccount(buildingID string) (Account, bool) {
	l.mu.RLock()
	defer l.mu.RUnlock()
	acc, ok := l.accounts[buildingID]
	if !ok {
		return Account{BuildingID: buildingID}, false
	}
	return *acc, true
}

func (l *Ledger) ListAccountsByWard(wardID string) []Account {
	l.mu.RLock()
	defer l.mu.RUnlock()
	out := make([]Account, 0)
	for _, a := range l.accounts {
		if wardID == "" || a.WardID == wardID {
			out = append(out, *a)
		}
	}
	return out
}

func (l *Ledger) ListTransactions() []Transaction {
	l.mu.RLock()
	defer l.mu.RUnlock()
	out := make([]Transaction, len(l.txs))
	copy(out, l.txs)
	return out
}

// Issue creates evidence-backed water credits. Rejects quarantined telemetry,
// internal transfers, missing evidence, and duplicate evidence references.
func (l *Ledger) Issue(id string, req IssueRequest, now time.Time) (Transaction, error) {
	if req.BuildingID == "" || req.EvidenceRef == "" || req.Actor == "" {
		return Transaction{}, errors.New("building_id, evidence_ref, and actor are required")
	}
	if req.QuantityKL <= 0 || math.IsNaN(req.QuantityKL) || math.IsInf(req.QuantityKL, 0) {
		return Transaction{}, errors.New("quantity must be positive and finite")
	}
	if req.MeasurementBoundary == "internal_transfer" || req.MeasurementBoundary == "transfer" {
		return Transaction{}, errors.New("cannot issue credits for internal tank transfers")
	}
	if !req.WaterQualityOK {
		return Transaction{}, errors.New("water quality compliance required for credit issuance")
	}
	if req.VerificationState == "QUARANTINE" || req.VerificationState == "" {
		return Transaction{}, errors.New("quarantined or unverified evidence cannot earn credits")
	}

	l.mu.Lock()
	defer l.mu.Unlock()
	if l.issuedRefs[req.EvidenceRef] {
		return Transaction{}, fmt.Errorf("duplicate issuance blocked for evidence_ref %q", req.EvidenceRef)
	}

	state := StateFinalized
	if req.VerificationState == "PROVISIONAL_ESCROW" {
		state = StateProvisional
	}

	qty := round4(req.QuantityKL)
	acc := l.getOrCreateAccountLocked(req.BuildingID, req.OrganisationID, req.WardID, now)
	if state == StateFinalized {
		acc.FinalizedBalance = round4(acc.FinalizedBalance + qty)
	} else {
		acc.ProvisionalBalance = round4(acc.ProvisionalBalance + qty)
	}
	acc.TotalIssued = round4(acc.TotalIssued + qty)
	acc.UpdatedAt = now.UTC()

	l.issuedRefs[req.EvidenceRef] = true
	tx := l.appendLocked(Transaction{
		ID:                   id,
		TxType:               TxIssue,
		SourceAccountID:      "TREASURY",
		DestinationAccountID: req.BuildingID,
		Quantity:             qty,
		Unit:                 "kL_credit",
		CreditState:          state,
		EvidenceRef:          req.EvidenceRef,
		Actor:                req.Actor,
		AuthorizationRef:     req.AuthorizationRef,
		IsSimulated:          req.IsSimulated,
		CreatedAt:            now.UTC(),
	})
	return tx, nil
}

// Transfer moves finalized credits between building accounts, preventing double-spending.
func (l *Ledger) Transfer(id, fromBuildingID, toBuildingID string, qty float64, evidenceRef, actor, authRef string, isSim bool, now time.Time) (Transaction, error) {
	if fromBuildingID == "" || toBuildingID == "" || fromBuildingID == toBuildingID {
		return Transaction{}, errors.New("distinct source and destination building_ids are required")
	}
	if actor == "" {
		return Transaction{}, errors.New("actor is required")
	}
	if qty <= 0 || math.IsNaN(qty) || math.IsInf(qty, 0) {
		return Transaction{}, errors.New("quantity must be positive")
	}

	l.mu.Lock()
	defer l.mu.Unlock()
	src, ok := l.accounts[fromBuildingID]
	if !ok || src.FinalizedBalance < qty {
		return Transaction{}, errors.New("insufficient finalized credit balance")
	}
	qty = round4(qty)
	dst := l.getOrCreateAccountLocked(toBuildingID, "", "", now)

	src.FinalizedBalance = round4(src.FinalizedBalance - qty)
	src.TotalTransferredOut = round4(src.TotalTransferredOut + qty)
	src.UpdatedAt = now.UTC()

	dst.FinalizedBalance = round4(dst.FinalizedBalance + qty)
	dst.TotalTransferredIn = round4(dst.TotalTransferredIn + qty)
	dst.UpdatedAt = now.UTC()

	tx := l.appendLocked(Transaction{
		ID:                   id,
		TxType:               TxTransfer,
		SourceAccountID:      fromBuildingID,
		DestinationAccountID: toBuildingID,
		Quantity:             qty,
		Unit:                 "kL_credit",
		CreditState:          StateFinalized,
		EvidenceRef:          evidenceRef,
		Actor:                actor,
		AuthorizationRef:     authRef,
		IsSimulated:          isSim,
		CreatedAt:            now.UTC(),
	})
	return tx, nil
}

// Redeem retires finalized credits for simulated municipal rebates or incentives.
func (l *Ledger) Redeem(id, buildingID string, qty float64, evidenceRef, actor, authRef string, isSim bool, now time.Time) (Transaction, error) {
	if buildingID == "" || actor == "" || qty <= 0 {
		return Transaction{}, errors.New("building_id, actor, and positive quantity are required")
	}
	l.mu.Lock()
	defer l.mu.Unlock()
	acc, ok := l.accounts[buildingID]
	if !ok || acc.FinalizedBalance < qty {
		return Transaction{}, errors.New("insufficient finalized credit balance for redemption")
	}
	qty = round4(qty)
	acc.FinalizedBalance = round4(acc.FinalizedBalance - qty)
	acc.TotalRedeemed = round4(acc.TotalRedeemed + qty)
	acc.UpdatedAt = now.UTC()

	tx := l.appendLocked(Transaction{
		ID:                   id,
		TxType:               TxRedeem,
		SourceAccountID:      buildingID,
		DestinationAccountID: "REDEEMED_POOL",
		Quantity:             qty,
		Unit:                 "kL_credit",
		CreditState:          StateFinalized,
		EvidenceRef:          evidenceRef,
		Actor:                actor,
		AuthorizationRef:     authRef,
		IsSimulated:          isSim,
		CreatedAt:            now.UTC(),
	})
	return tx, nil
}

// Reverse appends a compensating reversal transaction without mutating prior records.
func (l *Ledger) Reverse(id, targetTxID, actor, reason string, now time.Time) (Transaction, error) {
	if targetTxID == "" || actor == "" {
		return Transaction{}, errors.New("target_tx_id and actor are required")
	}
	l.mu.Lock()
	defer l.mu.Unlock()
	if l.reversedIDs[targetTxID] {
		return Transaction{}, errors.New("transaction already reversed")
	}
	var target *Transaction
	for i := range l.txs {
		if l.txs[i].ID == targetTxID {
			target = &l.txs[i]
			break
		}
	}
	if target == nil {
		return Transaction{}, errors.New("target transaction not found")
	}
	if target.TxType == TxReversal {
		return Transaction{}, errors.New("cannot reverse a reversal transaction")
	}

	// Compensate balances safely
	if dst, ok := l.accounts[target.DestinationAccountID]; ok {
		if target.CreditState == StateProvisional {
			if dst.ProvisionalBalance < target.Quantity {
				return Transaction{}, errors.New("insufficient provisional balance to reverse")
			}
			dst.ProvisionalBalance = round4(dst.ProvisionalBalance - target.Quantity)
		} else {
			if dst.FinalizedBalance < target.Quantity {
				return Transaction{}, errors.New("insufficient finalized balance to reverse")
			}
			dst.FinalizedBalance = round4(dst.FinalizedBalance - target.Quantity)
		}
		dst.UpdatedAt = now.UTC()
	}
	if src, ok := l.accounts[target.SourceAccountID]; ok {
		src.FinalizedBalance = round4(src.FinalizedBalance + target.Quantity)
		src.UpdatedAt = now.UTC()
	}

	l.reversedIDs[targetTxID] = true
	tx := l.appendLocked(Transaction{
		ID:                   id,
		TxType:               TxReversal,
		SourceAccountID:      target.DestinationAccountID,
		DestinationAccountID: target.SourceAccountID,
		Quantity:             target.Quantity,
		Unit:                 target.Unit,
		CreditState:          StateReversed,
		EvidenceRef:          "reversal:" + target.EvidenceRef + ":" + reason,
		Actor:                actor,
		ReversalOfTxID:       targetTxID,
		IsSimulated:          target.IsSimulated,
		CreatedAt:            now.UTC(),
	})
	return tx, nil
}

func (l *Ledger) Verify() error {
	l.mu.RLock()
	defer l.mu.RUnlock()
	prev := strings.Repeat("0", 64)
	for i, tx := range l.txs {
		if tx.Seq != int64(i) {
			return fmt.Errorf("sequence mismatch at index %d: got %d", i, tx.Seq)
		}
		if tx.PrevHash != prev {
			return fmt.Errorf("prev_hash mismatch at seq %d", tx.Seq)
		}
		expected := computeTxHash(tx)
		if tx.TxHash != expected {
			return fmt.Errorf("tx_hash tampered at seq %d", tx.Seq)
		}
		prev = tx.TxHash
	}
	return nil
}

func (l *Ledger) appendLocked(tx Transaction) Transaction {
	tx.Seq = int64(len(l.txs))
	if tx.Seq == 0 {
		tx.PrevHash = strings.Repeat("0", 64)
	} else {
		tx.PrevHash = l.txs[len(l.txs)-1].TxHash
	}
	tx.TxHash = computeTxHash(tx)
	l.txs = append(l.txs, tx)
	return tx
}

func computeTxHash(tx Transaction) string {
	canon := fmt.Sprintf("%d|%s|%s|%s|%.4f|%s|%s|%s|%s|%s|%s",
		tx.Seq, tx.TxType, tx.SourceAccountID, tx.DestinationAccountID,
		tx.Quantity, tx.Unit, tx.CreditState, tx.EvidenceRef, tx.Actor,
		tx.ReversalOfTxID, tx.PrevHash)
	sum := sha256.Sum256([]byte(canon))
	return hex.EncodeToString(sum[:])
}

func round4(v float64) float64 {
	return math.Round(v*10000) / 10000
}
