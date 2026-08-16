package circbuf

import (
	"errors"
	"testing"
)

func TestOverwriteOldest(t *testing.T) {
	b, err := New(3)
	if err != nil {
		t.Fatal(err)
	}
	b.Push("a")
	b.Push("b")
	b.Push("c")
	b.Push("d")
	got := b.Snapshot()
	if len(got) != 3 || got[0] != "b" || got[1] != "c" || got[2] != "d" {
		t.Fatalf("want [b c d], got %v", got)
	}
	if b.Len() != 3 {
		t.Fatalf("Len=%d want 3", b.Len())
	}
}

func TestSnapshotCopyIsolated(t *testing.T) {
	b, err := New(3)
	if err != nil {
		t.Fatal(err)
	}
	b.Push("a")
	b.Push("b")
	got := b.Snapshot()
	got[0] = "z"
	again := b.Snapshot()
	if again[0] != "a" {
		t.Fatalf("Snapshot copy leaked, got %v", again)
	}
}

func TestClearThenPush(t *testing.T) {
	b, err := New(3)
	if err != nil {
		t.Fatal(err)
	}
	b.Push("a")
	b.Push("b")
	b.Clear()
	if b.Len() != 0 {
		t.Fatalf("Len after Clear=%d", b.Len())
	}
	b.Push("x")
	got := b.Snapshot()
	if len(got) != 1 || got[0] != "x" {
		t.Fatalf("want [x], got %v", got)
	}
}

func TestNewInvalidCap(t *testing.T) {
	_, err := New(0)
	if !errors.Is(err, ErrInvalidCap) {
		t.Fatalf("want ErrInvalidCap, got %v", err)
	}
}
