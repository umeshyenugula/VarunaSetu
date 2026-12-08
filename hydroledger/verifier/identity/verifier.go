package identity

import (
	"crypto/ed25519"
	"errors"
	"fmt"
	"sync"
	"time"
)

const (
	DefaultWindow = 5 * time.Minute

	DefaultFutureSkew = 30 * time.Second

	maxDuration = time.Duration(1<<63 - 1)
)

type Config struct {
	Window     time.Duration
	FutureSkew time.Duration
}

func DefaultConfig() Config {
	return Config{Window: DefaultWindow, FutureSkew: DefaultFutureSkew}
}

func (c Config) Validate() error {
	if c.Window <= 0 {
		return fmt.Errorf("identity: config Window must be > 0, got %v", c.Window)
	}
	if c.FutureSkew < 0 {
		return fmt.Errorf("identity: config FutureSkew must be >= 0, got %v", c.FutureSkew)
	}
	if c.Window > maxDuration-c.FutureSkew {
		return errors.New("identity: config Window + FutureSkew overflows time.Duration")
	}
	return nil
}

type nonceKey struct {
	deviceID string
	nonce    string
}

type nonceEntry struct {
	key  nonceKey
	seen time.Time
}

type Verifier struct {
	cfg       Config
	keys      PublicKeyStore
	revoked   RevocationList
	retention time.Duration

	mu    sync.Mutex
	seen  map[nonceKey]time.Time
	queue []nonceEntry
	head  int
}

func NewVerifier(cfg Config, keys PublicKeyStore, revoked RevocationList) (*Verifier, error) {
	if err := cfg.Validate(); err != nil {
		return nil, err
	}
	if keys == nil {
		return nil, ErrNilKeyStore
	}
	if revoked == nil {
		return nil, ErrNilRevocationList
	}
	return &Verifier{
		cfg:       cfg,
		keys:      keys,
		revoked:   revoked,
		retention: cfg.Window + cfg.FutureSkew,
		seen:      make(map[nonceKey]time.Time),
	}, nil
}

func (v *Verifier) Config() Config { return v.cfg }

func (v *Verifier) Verify(env Envelope, now time.Time) (Message, error) {
	if now.IsZero() {
		return Message{}, ErrZeroNow
	}
	now = now.Round(0)

	if err := validateMessage(env.Message); err != nil {
		return Message{}, err
	}

	publicKey, err := v.keys.PublicKey(env.DeviceID)
	if err != nil {
		return Message{}, err
	}
	if len(publicKey) != ed25519.PublicKeySize {
		return Message{}, fmt.Errorf("%w: got %d bytes", ErrInvalidPublicKey, len(publicKey))
	}
	if v.revoked.IsRevoked(env.DeviceID) {
		return Message{}, fmt.Errorf("%w: %q", ErrDeviceRevoked, env.DeviceID)
	}
	if err := VerifySignature(env, publicKey); err != nil {
		return Message{}, err
	}

	timestamp := env.Timestamp.Round(0)
	age := now.Sub(timestamp)
	if age > v.cfg.Window {
		return Message{}, fmt.Errorf("%w: age %v exceeds %v", ErrTimestampTooOld, age, v.cfg.Window)
	}
	if age < -v.cfg.FutureSkew {
		return Message{}, fmt.Errorf("%w: timestamp is %v ahead of now (max %v)", ErrTimestampTooFuture, -age, v.cfg.FutureSkew)
	}

	if err := v.checkAndStoreNonce(env.DeviceID, env.Nonce, now); err != nil {
		return Message{}, err
	}

	msg := cloneMessage(env.Message)
	msg.Timestamp = timestamp
	return msg, nil
}

func (v *Verifier) checkAndStoreNonce(deviceID, nonce string, now time.Time) error {
	key := nonceKey{deviceID: deviceID, nonce: nonce}

	v.mu.Lock()
	defer v.mu.Unlock()

	v.pruneLocked(now)
	if _, ok := v.seen[key]; ok {
		return fmt.Errorf("%w: device %q", ErrNonceReused, deviceID)
	}
	v.seen[key] = now
	v.queue = append(v.queue, nonceEntry{key: key, seen: now})
	return nil
}

func (v *Verifier) pruneLocked(now time.Time) {
	for v.head < len(v.queue) {
		e := v.queue[v.head]
		if now.Sub(e.seen) <= v.retention {
			break
		}
		if seen, ok := v.seen[e.key]; ok && seen.Equal(e.seen) {
			delete(v.seen, e.key)
		}
		v.head++
	}
	if v.head > 0 && v.head*2 >= len(v.queue) {
		v.queue = append([]nonceEntry(nil), v.queue[v.head:]...)
		v.head = 0
	}
}
