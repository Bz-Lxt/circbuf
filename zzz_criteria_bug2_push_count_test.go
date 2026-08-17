package circbuf_test

import (
	"fmt"
	"sync"
	"testing"

	"github.com/Bz-Lxt/circbuf"
)

func TestParallelPushKeepsCount(t *testing.T) {
	b, err := circbuf.New(256)
	if err != nil {
		t.Fatal(err)
	}
	const n = 200
	start := make(chan struct{})
	var wg sync.WaitGroup
	wg.Add(n)
	for i := 0; i < n; i++ {
		i := i
		go func() {
			defer wg.Done()
			<-start
			b.Push(fmt.Sprintf("item-%d", i))
		}()
	}
	close(start)
	wg.Wait()
	if b.Len() != n {
		t.Fatalf("len=%d want %d", b.Len(), n)
	}
}
