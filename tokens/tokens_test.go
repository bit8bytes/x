package tokens_test

import (
	"crypto/sha256"
	"encoding/hex"
	"testing"

	"github.com/bit8bytes/x/tokens"
)

// A shorter token silently weakens security.
func TestNewLength(t *testing.T) {
	for _, size := range []int{8, 16, 32, 64} {
		tok := tokens.New(size)
		if len(tok) != size {
			t.Fatalf("size %d: got length %d", size, len(tok))
		}
	}
}

// Equal tokens would break auth flows that rely on uniqueness.
func TestNewUnique(t *testing.T) {
	a, b := tokens.New(32), tokens.New(32)
	if a.Hex() == b.Hex() {
		t.Fatal("two generated tokens are equal")
	}
}

// A truncated hex string causes token lookup mismatches.
func TestHexLength(t *testing.T) {
	tok := tokens.New(32)
	if got := len(tok.Hex()); got != 64 {
		t.Fatalf("got hex length %d, want 64", got)
	}
}

// Hash must be deterministic so a stored hash can be compared against a resubmitted token.
func TestHashDeterministic(t *testing.T) {
	sum := sha256.Sum256([]byte("hello"))
	want := hex.EncodeToString(sum[:])
	got := hex.EncodeToString(tokens.Hash("hello"))
	if got != want {
		t.Fatalf("got %s, want %s", got, want)
	}
}
