package trace_test

import (
	"context"
	"testing"

	"github.com/bit8bytes/x/trace"
)

func TestRoundtrip(t *testing.T) {
	ctx := trace.NewContext(context.Background(), "abc-123")
	got := trace.From(ctx)
	if got.String() != "abc-123" {
		t.Fatalf("got %q, want %q", got, "abc-123")
	}
}

func TestFromEmpty(t *testing.T) {
	got := trace.From(context.Background())
	if got.String() != "" {
		t.Fatalf("got %q, want empty string", got)
	}
}
