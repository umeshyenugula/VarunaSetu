package identity

import (
	"crypto/ed25519"
	"fmt"
	"sync"
)

type PublicKeyStore interface {
	PublicKey(deviceID string) (ed25519.PublicKey, error)
}

type RevocationList interface {
	IsRevoked(deviceID string) bool
}

type Enroller interface {
	Enroll(deviceID string, publicKey ed25519.PublicKey) error
}

type RevocationSet struct {
	mu      sync.RWMutex
	revoked map[string]struct{}
}

func NewRevocationSet() *RevocationSet {
	return &RevocationSet{revoked: make(map[string]struct{})}
}

func (s *RevocationSet) Revoke(deviceID string) error {
	if err := validateDeviceID(deviceID); err != nil {
		return err
	}
	s.mu.Lock()
	s.revoked[deviceID] = struct{}{}
	s.mu.Unlock()
	return nil
}

func (s *RevocationSet) IsRevoked(deviceID string) bool {
	s.mu.RLock()
	_, ok := s.revoked[deviceID]
	s.mu.RUnlock()
	return ok
}

type Registry struct {
	mu          sync.RWMutex
	keys        map[string]ed25519.PublicKey
	revocations *RevocationSet
}

func NewRegistry() *Registry {
	return &Registry{
		keys:        make(map[string]ed25519.PublicKey),
		revocations: NewRevocationSet(),
	}
}

func (r *Registry) Enroll(deviceID string, publicKey ed25519.PublicKey) error {
	if err := validateDeviceID(deviceID); err != nil {
		return err
	}
	if len(publicKey) != ed25519.PublicKeySize {
		return fmt.Errorf("%w: got %d bytes", ErrInvalidPublicKey, len(publicKey))
	}
	key := append(ed25519.PublicKey(nil), publicKey...)

	r.mu.Lock()
	defer r.mu.Unlock()
	if r.revocations.IsRevoked(deviceID) {
		return fmt.Errorf("%w: %q", ErrDeviceRevoked, deviceID)
	}
	if _, ok := r.keys[deviceID]; ok {
		return fmt.Errorf("%w: %q", ErrDeviceAlreadyEnrolled, deviceID)
	}
	r.keys[deviceID] = key
	return nil
}

func (r *Registry) PublicKey(deviceID string) (ed25519.PublicKey, error) {
	r.mu.RLock()
	key, ok := r.keys[deviceID]
	r.mu.RUnlock()
	if !ok {
		return nil, fmt.Errorf("%w: %q", ErrUnknownDevice, deviceID)
	}
	return append(ed25519.PublicKey(nil), key...), nil
}

func (r *Registry) Enrolled(deviceID string) bool {
	r.mu.RLock()
	_, ok := r.keys[deviceID]
	r.mu.RUnlock()
	return ok
}

func (r *Registry) Revoke(deviceID string) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.revocations.Revoke(deviceID)
}

func (r *Registry) IsRevoked(deviceID string) bool {
	return r.revocations.IsRevoked(deviceID)
}
