package witness

import (
	"context"
	"path/filepath"
	"testing"
	"time"
)

func TestWitnessAndConsistency(t *testing.T) {
	ctx := context.Background()
	now := time.Now().UTC()
	signer, err := NewLocalDevSigner("dev-k1")
	if err != nil {
		t.Fatal(err)
	}
	w := NewPersistentStorageWitness(filepath.Join(t.TempDir(), "witness.jsonl"))
	cp, err := SignAndPublish(ctx, signer, w, 10, "abcd1234", now)
	if err != nil {
		t.Fatal(err)
	}
	got, err := w.Latest(ctx)
	if err != nil || got.HeadHash != cp.HeadHash {
		t.Fatalf("latest mismatch: %v %+v", err, got)
	}
	if err := VerifyConsistency("abcd1234", got); err != nil {
		t.Fatal(err)
	}
	if err := VerifyConsistency("tampered999", got); err == nil {
		t.Fatal("expected witness inconsistency error on tampered hash")
	}
}
