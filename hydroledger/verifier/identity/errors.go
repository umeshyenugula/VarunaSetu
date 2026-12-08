package identity

import "errors"

var (
	ErrInvalidDeviceID = errors.New("identity: device id must be 1..128 bytes")

	ErrInvalidPublicKey = errors.New("identity: public key must be 32 bytes")

	ErrInvalidPrivateKey = errors.New("identity: private key must be 64 bytes")

	ErrInvalidSeed = errors.New("identity: seed must be 32 bytes")

	ErrSignatureSize = errors.New("identity: signature must be 64 bytes")

	ErrSignatureInvalid = errors.New("identity: signature verification failed")

	ErrNonceInvalid = errors.New("identity: nonce must be 1..128 bytes")

	ErrPayloadTooLarge = errors.New("identity: payload exceeds 64 KiB")

	ErrTimestampZero = errors.New("identity: timestamp is zero")

	ErrZeroNow = errors.New("identity: verification time is zero")

	ErrUnknownDevice = errors.New("identity: device is not enrolled")

	ErrDeviceRevoked = errors.New("identity: device is revoked")

	ErrDeviceAlreadyEnrolled = errors.New("identity: device is already enrolled")

	ErrNonceReused = errors.New("identity: nonce has already been used")

	ErrTimestampTooOld = errors.New("identity: timestamp is older than the replay window")

	ErrTimestampTooFuture = errors.New("identity: timestamp is too far in the future")

	ErrNilKeyStore = errors.New("identity: nil public key store")

	ErrNilRevocationList = errors.New("identity: nil revocation list")
)
