// Package witness provides external checkpoint witnessing and KMS signing
// abstractions for VarunaSetu's SHA-256 audit ledger.
// Note: A hash chain alone detects tampering only relative to a trusted head
// or external witness; it does not by itself prevent privileged DB rewrites.
package witness

import (
	"bytes"
	"context"
	"crypto/ed25519"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"sync"
	"time"
)

type Checkpoint struct {
	Schema         string    `json:"schema"`
	Seq            int64     `json:"seq"`
	HeadHash       string    `json:"head_hash"`
	KeyID          string    `json:"key_id"`
	SignatureHex   string    `json:"signature_hex"`
	WitnessRef     string    `json:"witness_ref"`
	CheckpointTime time.Time `json:"checkpoint_time"`
}

type KMSSigner interface {
	KeyID() string
	Sign(ctx context.Context, msg []byte) ([]byte, error)
	Verify(msg, sig []byte) bool
}

type LocalDevSigner struct {
	keyID string
	priv  ed25519.PrivateKey
	pub   ed25519.PublicKey
}

func NewLocalDevSigner(keyID string) (*LocalDevSigner, error) {
	pub, priv, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		return nil, err
	}
	if keyID == "" {
		keyID = "local-dev-ed25519"
	}
	return &LocalDevSigner{keyID: keyID, priv: priv, pub: pub}, nil
}

func (s *LocalDevSigner) KeyID() string { return s.keyID }
func (s *LocalDevSigner) Sign(_ context.Context, msg []byte) ([]byte, error) {
	return ed25519.Sign(s.priv, msg), nil
}
func (s *LocalDevSigner) Verify(msg, sig []byte) bool {
	return ed25519.Verify(s.pub, msg, sig)
}

type Witness interface {
	Name() string
	Publish(ctx context.Context, cp Checkpoint) (string, error)
	Latest(ctx context.Context) (Checkpoint, error)
	Healthy(ctx context.Context) bool
}

// LocalDevWitness stores checkpoints in memory for local development & tests.
type LocalDevWitness struct {
	mu  sync.RWMutex
	cps []Checkpoint
}

func NewLocalDevWitness() *LocalDevWitness { return &LocalDevWitness{} }
func (w *LocalDevWitness) Name() string     { return "local_dev_witness" }
func (w *LocalDevWitness) Publish(_ context.Context, cp Checkpoint) (string, error) {
	w.mu.Lock()
	defer w.mu.Unlock()
	ref := fmt.Sprintf("local://seq-%d", cp.Seq)
	cp.WitnessRef = ref
	w.cps = append(w.cps, cp)
	return ref, nil
}
func (w *LocalDevWitness) Latest(_ context.Context) (Checkpoint, error) {
	w.mu.RLock()
	defer w.mu.RUnlock()
	if len(w.cps) == 0 {
		return Checkpoint{}, errors.New("no checkpoints published")
	}
	return w.cps[len(w.cps)-1], nil
}
func (w *LocalDevWitness) Healthy(_ context.Context) bool { return true }

// PersistentStorageWitness appends checkpoints to an independent local/volume JSONL file.
type PersistentStorageWitness struct {
	mu   sync.Mutex
	path string
}

func NewPersistentStorageWitness(path string) *PersistentStorageWitness {
	return &PersistentStorageWitness{path: path}
}
func (w *PersistentStorageWitness) Name() string { return "persistent_storage_witness" }
func (w *PersistentStorageWitness) Publish(_ context.Context, cp Checkpoint) (string, error) {
	w.mu.Lock()
	defer w.mu.Unlock()
	if err := os.MkdirAll(filepath.Dir(w.path), 0o755); err != nil {
		return "", err
	}
	f, err := os.OpenFile(w.path, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o644)
	if err != nil {
		return "", err
	}
	defer f.Close()
	cp.WitnessRef = "file://" + w.path
	b, _ := json.Marshal(cp)
	if _, err := f.Write(append(b, '\n')); err != nil {
		return "", err
	}
	return cp.WitnessRef, nil
}
func (w *PersistentStorageWitness) Latest(_ context.Context) (Checkpoint, error) {
	w.mu.Lock()
	defer w.mu.Unlock()
	b, err := os.ReadFile(w.path)
	if err != nil {
		return Checkpoint{}, err
	}
	lines := bytes.Split(bytes.TrimSpace(b), []byte("\n"))
	if len(lines) == 0 {
		return Checkpoint{}, errors.New("empty witness log")
	}
	var cp Checkpoint
	if err := json.Unmarshal(lines[len(lines)-1], &cp); err != nil {
		return Checkpoint{}, err
	}
	return cp, nil
}
func (w *PersistentStorageWitness) Healthy(_ context.Context) bool { return w.path != "" }

// RemoteHTTPWitness posts signed checkpoints to a configurable external witness endpoint.
type RemoteHTTPWitness struct {
	Endpoint string
	Client   *http.Client
}

func (w *RemoteHTTPWitness) Name() string { return "remote_http_witness" }
func (w *RemoteHTTPWitness) Publish(ctx context.Context, cp Checkpoint) (string, error) {
	if w.Endpoint == "" {
		return "", errors.New("remote witness endpoint not configured")
	}
	c := w.Client
	if c == nil {
		c = &http.Client{Timeout: 5 * time.Second}
	}
	b, _ := json.Marshal(cp)
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, w.Endpoint, bytes.NewReader(b))
	if err != nil {
		return "", err
	}
	req.Header.Set("Content-Type", "application/json")
	resp, err := c.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	if resp.StatusCode >= 300 {
		return "", fmt.Errorf("remote witness returned %d", resp.StatusCode)
	}
	return w.Endpoint, nil
}
func (w *RemoteHTTPWitness) Latest(_ context.Context) (Checkpoint, error) {
	return Checkpoint{}, errors.New("remote latest lookup requires configured query endpoint")
}
func (w *RemoteHTTPWitness) Healthy(_ context.Context) bool { return w.Endpoint != "" }

func SignAndPublish(ctx context.Context, signer KMSSigner, w Witness, seq int64, headHash string, now time.Time) (Checkpoint, error) {
	msg := []byte(fmt.Sprintf("varunasetu:checkpoint:%d:%s:%s", seq, headHash, now.UTC().Format(time.RFC3339)))
	sig, err := signer.Sign(ctx, msg)
	if err != nil {
		return Checkpoint{}, err
	}
	cp := Checkpoint{
		Schema:         "varunasetu.checkpoint.v1",
		Seq:            seq,
		HeadHash:       headHash,
		KeyID:          signer.KeyID(),
		SignatureHex:   hex.EncodeToString(sig),
		CheckpointTime: now.UTC(),
	}
	ref, err := w.Publish(ctx, cp)
	if err != nil {
		return Checkpoint{}, err
	}
	cp.WitnessRef = ref
	return cp, nil
}

func VerifyConsistency(localHashAtSeq string, witnessCP Checkpoint) error {
	if localHashAtSeq != witnessCP.HeadHash {
		return fmt.Errorf("witness inconsistency at seq %d: local=%s witness=%s", witnessCP.Seq, localHashAtSeq, witnessCP.HeadHash)
	}
	return nil
}
