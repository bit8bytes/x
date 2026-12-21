package nonce_test

import (
	"context"
	"testing"

	"github.com/bit8bytes/x/nonce"
)

// A mismatched nonce breaks CSP validation for the request.
func TestRoundtrip(t *testing.T) {
	ctx := nonce.NewContext(context.Background(), "abc-123")
	if got := nonce.From(ctx); got != "abc-123" {
		t.Fatalf("got %q, want %q", got, "abc-123")
	}
}

// Callers must be able to detect a missing nonce without panicking.
func TestFromEmpty(t *testing.T) {
	if got := nonce.From(context.Background()); got != "" {
		t.Fatalf("got %q, want empty string", got)
	}
}
