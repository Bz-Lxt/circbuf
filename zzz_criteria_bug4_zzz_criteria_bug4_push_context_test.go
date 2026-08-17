package circbuf_test

import (
	"context"
	"errors"
	"testing"

	"github.com/Bz-Lxt/circbuf"
)

func TestPushContextCanceledKeepsEmpty(t *testing.T) {
	b, err := circbuf.New(8)
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if err := b.PushContext(ctx, "x"); !errors.Is(err, context.Canceled) {
		t.Fatalf("want context.Canceled, got %v", err)
	}
	if b.Len() != 0 {
		t.Fatalf("len=%d want 0", b.Len())
	}
}
