package circbuf_test

import (
	"testing"

	"github.com/Bz-Lxt/circbuf"
)

func TestListedItemsDoNotAliasAcrossCalls(t *testing.T) {
	b, err := circbuf.New(4)
	if err != nil {
		t.Fatal(err)
	}
	b.Push("a")
	b.Push("b")
	first := b.Snapshot()
	second := b.Snapshot()
	if len(first) < 2 {
		t.Fatalf("got %v", first)
	}
	first[0] = "mutated"
	if second[0] == "mutated" {
		t.Fatalf("caller edit leaked into the other listing: %v", second)
	}
}
