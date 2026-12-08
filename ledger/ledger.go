package ledger

import (
	"crypto/ed25519"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"sync"
	"time"
)

const (
	SchemaV1     = "hydroledger.ledger.entry.v1"
	CheckpointV1 = "hydroledger.ledger.checkpoint.v1"
	GenesisPrev  = "0000000000000000000000000000000000000000000000000000000000000000"
	HashHexLen   = 64
)

var (
	ErrEmptyEventRef     = errors.New("ledger: event reference must not be empty")
	ErrEventRefControl   = errors.New("ledger: event reference must not contain newline/control line breaks")
	ErrSequenceGap       = errors.New("ledger: sequence number gap or rewind")
	ErrPrevHashMismatch  = errors.New("ledger: previous hash mismatch")
	ErrHashMismatch      = errors.New("ledger: entry hash mismatch")
	ErrEmptyChain        = errors.New("ledger: chain is empty")
	ErrInvalidCheckpoint = errors.New("ledger: invalid checkpoint")
	ErrCheckpointSig     = errors.New("ledger: checkpoint signature invalid")
	ErrCheckpointChain   = errors.New("ledger: checkpoint does not match chain head")
	ErrNilSigner         = errors.New("ledger: nil signer")
	ErrNilPublicKey      = errors.New("ledger: nil public key")
	ErrInterval          = errors.New("ledger: checkpoint interval must be > 0")
)

type Entry struct {
	Seq       uint64    `json:"seq"`
	EventRef  string    `json:"event_ref"`
	PrevHash  string    `json:"prev_hash"`
	Hash      string    `json:"hash"`
	Timestamp time.Time `json:"timestamp"`
}

func (e Entry) CanonicalBytes() []byte {
	ts := e.Timestamp.UTC().Format(time.RFC3339Nano)
	s := strings.Join([]string{
		SchemaV1,
		strconv.FormatUint(e.Seq, 10),
		e.EventRef,
		strings.ToLower(e.PrevHash),
		ts,
	}, "\n")
	return []byte(s)
}

func (e Entry) ComputeHash() string {
	sum := sha256.Sum256(e.CanonicalBytes())
	return hex.EncodeToString(sum[:])
}

func (e Entry) Validate() error {
	if e.EventRef == "" {
		return ErrEmptyEventRef
	}
	if strings.ContainsAny(e.EventRef, "\n\r") {
		return ErrEventRefControl
	}
	if len(e.PrevHash) != HashHexLen {
		return fmt.Errorf("ledger: prev_hash must be %d hex chars", HashHexLen)
	}
	if _, err := hex.DecodeString(e.PrevHash); err != nil {
		return fmt.Errorf("ledger: prev_hash not hex: %w", err)
	}
	if len(e.Hash) != HashHexLen {
		return fmt.Errorf("ledger: hash must be %d hex chars", HashHexLen)
	}
	if _, err := hex.DecodeString(e.Hash); err != nil {
		return fmt.Errorf("ledger: hash not hex: %w", err)
	}
	if e.Timestamp.IsZero() {
		return fmt.Errorf("ledger: timestamp is zero")
	}
	return nil
}

type Ledger struct {
	mu      sync.RWMutex
	entries []Entry
}

func New() *Ledger { return &Ledger{} }

func (l *Ledger) Append(eventRef string, ts time.Time) (Entry, error) {
	l.mu.Lock()
	defer l.mu.Unlock()
	var seq uint64
	prev := GenesisPrev
	if n := len(l.entries); n > 0 {
		last := l.entries[n-1]
		seq = last.Seq + 1
		prev = last.Hash
	}
	e := Entry{Seq: seq, EventRef: eventRef, PrevHash: prev, Timestamp: ts.UTC()}
	if err := e.Validate(); err != nil {

		if err2 := validatePreHash(e); err2 != nil {
			return Entry{}, err2
		}
	} else if err := validatePreHash(e); err != nil {
		return Entry{}, err
	}
	e.Hash = e.ComputeHash()
	if err := e.Validate(); err != nil {
		return Entry{}, err
	}
	l.entries = append(l.entries, e)
	return e, nil
}

func validatePreHash(e Entry) error {
	if e.EventRef == "" {
		return ErrEmptyEventRef
	}
	if strings.ContainsAny(e.EventRef, "\n\r") {
		return ErrEventRefControl
	}
	if len(e.PrevHash) != HashHexLen {
		return fmt.Errorf("ledger: prev_hash must be %d hex chars", HashHexLen)
	}
	if _, err := hex.DecodeString(e.PrevHash); err != nil {
		return fmt.Errorf("ledger: prev_hash not hex: %w", err)
	}
	if e.Timestamp.IsZero() {
		return fmt.Errorf("ledger: timestamp is zero")
	}
	return nil
}

func (l *Ledger) Entries() []Entry {
	l.mu.RLock()
	defer l.mu.RUnlock()
	out := make([]Entry, len(l.entries))
	copy(out, l.entries)
	return out
}

func (l *Ledger) Head() (Entry, bool) {
	l.mu.RLock()
	defer l.mu.RUnlock()
	if len(l.entries) == 0 {
		return Entry{}, false
	}
	return l.entries[len(l.entries)-1], true
}

func (l *Ledger) Len() int {
	l.mu.RLock()
	defer l.mu.RUnlock()
	return len(l.entries)
}

func (l *Ledger) Verify() error {
	l.mu.RLock()
	defer l.mu.RUnlock()
	return VerifyEntries(l.entries)
}

func VerifyEntries(entries []Entry) error {
	for i, e := range entries {
		if err := e.Validate(); err != nil {
			return fmt.Errorf("ledger: entry %d: %w", i, err)
		}
		wantSeq := uint64(i)
		if i > 0 {
			wantSeq = entries[i-1].Seq + 1
		}
		if e.Seq != wantSeq {
			return fmt.Errorf("%w: index %d has seq %d want %d", ErrSequenceGap, i, e.Seq, wantSeq)
		}
		wantPrev := GenesisPrev
		if i > 0 {
			wantPrev = entries[i-1].Hash
		}
		if !strings.EqualFold(e.PrevHash, wantPrev) {
			return fmt.Errorf("%w: index %d", ErrPrevHashMismatch, i)
		}
		got := e.ComputeHash()
		if !strings.EqualFold(got, e.Hash) {
			return fmt.Errorf("%w: index %d computed %s stored %s", ErrHashMismatch, i, got, e.Hash)
		}
	}
	return nil
}

func (l *Ledger) ReplaceEntriesForTest(entries []Entry) {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.entries = append([]Entry(nil), entries...)
}

type Checkpoint struct {
	Schema    string    `json:"schema"`
	Seq       uint64    `json:"seq"`
	HeadHash  string    `json:"head_hash"`
	Timestamp time.Time `json:"timestamp"`
	Signature []byte    `json:"signature"`
	KeyID     string    `json:"key_id,omitempty"`
}

func (c Checkpoint) CheckpointMessage() []byte {
	ts := c.Timestamp.UTC().Format(time.RFC3339Nano)
	s := strings.Join([]string{
		CheckpointV1,
		strconv.FormatUint(c.Seq, 10),
		strings.ToLower(c.HeadHash),
		ts,
		c.KeyID,
	}, "\n")
	return []byte(s)
}

func SignCheckpoint(priv ed25519.PrivateKey, keyID string, head Entry, ts time.Time) (Checkpoint, error) {
	if len(priv) != ed25519.PrivateKeySize {
		return Checkpoint{}, ErrNilSigner
	}
	c := Checkpoint{
		Schema:    CheckpointV1,
		Seq:       head.Seq,
		HeadHash:  strings.ToLower(head.Hash),
		Timestamp: ts.UTC(),
		KeyID:     keyID,
	}
	c.Signature = ed25519.Sign(priv, c.CheckpointMessage())
	return c, nil
}

func VerifyCheckpoint(pub ed25519.PublicKey, c Checkpoint, head Entry) error {
	if len(pub) != ed25519.PublicKeySize {
		return ErrNilPublicKey
	}
	if c.Schema != CheckpointV1 || len(c.HeadHash) != HashHexLen {
		return ErrInvalidCheckpoint
	}
	if c.Seq != head.Seq || !strings.EqualFold(c.HeadHash, head.Hash) {
		return ErrCheckpointChain
	}
	if len(c.Signature) != ed25519.SignatureSize || !ed25519.Verify(pub, c.CheckpointMessage(), c.Signature) {
		return ErrCheckpointSig
	}
	return nil
}

type Witness interface {
	Publish(ctxTimestamp time.Time, c Checkpoint) error
}

type Checkpointer struct {
	interval uint64
	priv     ed25519.PrivateKey
	keyID    string
	witness  Witness
}

func NewCheckpointer(interval uint64, priv ed25519.PrivateKey, keyID string, witness Witness) (*Checkpointer, error) {
	if interval == 0 {
		return nil, ErrInterval
	}
	return &Checkpointer{interval: interval, priv: append(ed25519.PrivateKey(nil), priv...), keyID: keyID, witness: witness}, nil
}

func (c *Checkpointer) MaybeCheckpoint(head Entry, ts time.Time) (*Checkpoint, error) {
	if c == nil {
		return nil, nil
	}
	if (head.Seq+1)%c.interval != 0 {
		return nil, nil
	}
	cp, err := SignCheckpoint(c.priv, c.keyID, head, ts)
	if err != nil {
		return nil, err
	}
	if c.witness != nil {
		if err := c.witness.Publish(ts, cp); err != nil {
			return nil, err
		}
	}
	return &cp, nil
}
