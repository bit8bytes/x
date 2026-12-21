package trace_test

import (
	"context"
	"testing"

	"github.com/bit8bytes/x/trace"
)

// A mismatched ID means log lines from different services cannot be correlated.
func TestRoundtrip(t *testing.T) {
	ctx := trace.NewContext(context.Background(), "abc-123")
	if got := trace.From(ctx); got != "abc-123" {
		t.Fatalf("got %q, want %q", got, "abc-123")
	}
}

// Callers must be able to check for a missing trace ID without panicking.
func TestFromEmpty(t *testing.T) {
	if got := trace.From(context.Background()); got != "" {
		t.Fatalf("got %q, want empty string", got)
	}
}
