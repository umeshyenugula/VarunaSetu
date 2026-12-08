package identity

import (
	"crypto/ed25519"
	"crypto/rand"
	"encoding/base64"
	"encoding/binary"
	"fmt"
	"time"
)

const (
	MaxDeviceIDBytes = 128

	MaxNonceBytes = 128

	MaxPayloadBytes = 64 * 1024

	signingDomain = "hydroledger/identity/telemetry/v1"
)

type Message struct {
	DeviceID  string
	Timestamp time.Time
	Nonce     string
	Payload   []byte
}

type Envelope struct {
	Message
	Signature []byte
}

type KeyPair struct {
	deviceID   string
	publicKey  ed25519.PublicKey
	privateKey ed25519.PrivateKey
}

func GenerateKeyPair(deviceID string) (*KeyPair, error) {
	if err := validateDeviceID(deviceID); err != nil {
		return nil, err
	}
	publicKey, privateKey, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		return nil, fmt.Errorf("identity: generate key: %w", err)
	}
	return &KeyPair{
		deviceID:   deviceID,
		publicKey:  append(ed25519.PublicKey(nil), publicKey...),
		privateKey: append(ed25519.PrivateKey(nil), privateKey...),
	}, nil
}

func NewKeyPair(deviceID string, privateKey ed25519.PrivateKey) (*KeyPair, error) {
	if err := validateDeviceID(deviceID); err != nil {
		return nil, err
	}
	if len(privateKey) != ed25519.PrivateKeySize {
		return nil, fmt.Errorf("%w: got %d bytes", ErrInvalidPrivateKey, len(privateKey))
	}
	priv := append(ed25519.PrivateKey(nil), privateKey...)
	pub, ok := priv.Public().(ed25519.PublicKey)
	if !ok || len(pub) != ed25519.PublicKeySize {
		return nil, ErrInvalidPrivateKey
	}
	return &KeyPair{
		deviceID:   deviceID,
		publicKey:  append(ed25519.PublicKey(nil), pub...),
		privateKey: priv,
	}, nil
}

func NewKeyPairFromSeed(deviceID string, seed []byte) (*KeyPair, error) {
	if err := validateDeviceID(deviceID); err != nil {
		return nil, err
	}
	if len(seed) != ed25519.SeedSize {
		return nil, fmt.Errorf("%w: got %d bytes", ErrInvalidSeed, len(seed))
	}
	return NewKeyPair(deviceID, ed25519.NewKeyFromSeed(seed))
}

func (k *KeyPair) DeviceID() string { return k.deviceID }

func (k *KeyPair) PublicKey() ed25519.PublicKey {
	return append(ed25519.PublicKey(nil), k.publicKey...)
}

func (k *KeyPair) PrivateKey() ed25519.PrivateKey {
	return append(ed25519.PrivateKey(nil), k.privateKey...)
}

func (k *KeyPair) Seed() []byte { return k.privateKey.Seed() }

func (k *KeyPair) Signer() *Signer {
	return &Signer{
		deviceID:   k.deviceID,
		publicKey:  append(ed25519.PublicKey(nil), k.publicKey...),
		privateKey: append(ed25519.PrivateKey(nil), k.privateKey...),
	}
}

type Signer struct {
	deviceID   string
	publicKey  ed25519.PublicKey
	privateKey ed25519.PrivateKey
}

func NewSigner(deviceID string, privateKey ed25519.PrivateKey) (*Signer, error) {
	if err := validateDeviceID(deviceID); err != nil {
		return nil, err
	}
	if len(privateKey) != ed25519.PrivateKeySize {
		return nil, fmt.Errorf("%w: got %d bytes", ErrInvalidPrivateKey, len(privateKey))
	}
	priv := append(ed25519.PrivateKey(nil), privateKey...)
	pub, ok := priv.Public().(ed25519.PublicKey)
	if !ok || len(pub) != ed25519.PublicKeySize {
		return nil, ErrInvalidPrivateKey
	}
	return &Signer{
		deviceID:   deviceID,
		publicKey:  append(ed25519.PublicKey(nil), pub...),
		privateKey: priv,
	}, nil
}

func (s *Signer) DeviceID() string { return s.deviceID }

func (s *Signer) PublicKey() ed25519.PublicKey {
	return append(ed25519.PublicKey(nil), s.publicKey...)
}

func (s *Signer) Sign(timestamp time.Time, nonce string, payload []byte) (Envelope, error) {
	msg := Message{
		DeviceID:  s.deviceID,
		Timestamp: timestamp.Round(0),
		Nonce:     nonce,
		Payload:   payload,
	}
	if err := validateMessage(msg); err != nil {
		return Envelope{}, err
	}
	msg.Payload = append([]byte(nil), payload...)
	signature := ed25519.Sign(s.privateKey, signingBytes(msg))
	return Envelope{Message: msg, Signature: signature}, nil
}

func NewNonce() (string, error) {
	var b [16]byte
	if _, err := rand.Read(b[:]); err != nil {
		return "", fmt.Errorf("identity: read random nonce: %w", err)
	}
	return base64.RawURLEncoding.EncodeToString(b[:]), nil
}

func VerifySignature(env Envelope, publicKey ed25519.PublicKey) error {
	if len(publicKey) != ed25519.PublicKeySize {
		return fmt.Errorf("%w: got %d bytes", ErrInvalidPublicKey, len(publicKey))
	}
	if err := validateMessage(env.Message); err != nil {
		return err
	}
	if len(env.Signature) != ed25519.SignatureSize {
		return fmt.Errorf("%w: got %d bytes", ErrSignatureSize, len(env.Signature))
	}
	if !ed25519.Verify(publicKey, signingBytes(env.Message), env.Signature) {
		return ErrSignatureInvalid
	}
	return nil
}

func signingBytes(m Message) []byte {
	buf := make([]byte, 0, len(signingDomain)+1+4+len(m.DeviceID)+8+4+4+len(m.Nonce)+4+len(m.Payload))
	buf = append(buf, signingDomain...)
	buf = append(buf, 0)
	buf = appendString(buf, m.DeviceID)
	buf = appendInt64(buf, m.Timestamp.Unix())
	buf = appendUint32(buf, uint32(m.Timestamp.Nanosecond()))
	buf = appendString(buf, m.Nonce)
	buf = appendBytes(buf, m.Payload)
	return buf
}

func appendString(dst []byte, s string) []byte {
	dst = appendUint32(dst, uint32(len(s)))
	return append(dst, s...)
}

func appendBytes(dst []byte, b []byte) []byte {
	dst = appendUint32(dst, uint32(len(b)))
	return append(dst, b...)
}

func appendUint32(dst []byte, v uint32) []byte {
	var b [4]byte
	binary.BigEndian.PutUint32(b[:], v)
	return append(dst, b[:]...)
}

func appendInt64(dst []byte, v int64) []byte {
	var b [8]byte
	binary.BigEndian.PutUint64(b[:], uint64(v))
	return append(dst, b[:]...)
}

func validateDeviceID(deviceID string) error {
	if len(deviceID) == 0 || len(deviceID) > MaxDeviceIDBytes {
		return fmt.Errorf("%w: got %d bytes", ErrInvalidDeviceID, len(deviceID))
	}
	return nil
}

func validateMessage(m Message) error {
	if err := validateDeviceID(m.DeviceID); err != nil {
		return err
	}
	if m.Timestamp.IsZero() {
		return ErrTimestampZero
	}
	if len(m.Nonce) == 0 || len(m.Nonce) > MaxNonceBytes {
		return fmt.Errorf("%w: got %d bytes", ErrNonceInvalid, len(m.Nonce))
	}
	if len(m.Payload) > MaxPayloadBytes {
		return fmt.Errorf("%w: got %d bytes", ErrPayloadTooLarge, len(m.Payload))
	}
	return nil
}

func cloneMessage(m Message) Message {
	m.Payload = append([]byte(nil), m.Payload...)
	return m
}
