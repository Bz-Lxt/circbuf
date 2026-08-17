package circbuf

import (
	"context"
	"errors"
	"sync"
)

// ErrInvalidCap is returned when capacity is not positive.
var ErrInvalidCap = errors.New("circbuf: invalid cap")

// Buf is a fixed-capacity ring of strings.
type Buf struct {
	mu   sync.Mutex
	data []string
	head int
	n    int
	capn int
}

// New creates a ring with the given capacity.
func New(cap int) (*Buf, error) {
	if cap <= 0 {
		return nil, ErrInvalidCap
	}
	return &Buf{
		data: make([]string, cap),
		capn: cap,
	}, nil
}

// Push appends v, overwriting the oldest item when full.
func (b *Buf) Push(v string) {
	b.mu.Lock()
	defer b.mu.Unlock()
	if b.n < b.capn {
		b.data[(b.head+b.n)%b.capn] = v
		b.n++
		return
	}
	b.data[b.head] = v
	b.head = (b.head + 1) % b.capn
}

// Snapshot returns a copy from oldest to newest.
func (b *Buf) Snapshot() []string {
	b.mu.Lock()
	defer b.mu.Unlock()
	out := make([]string, b.n)
	for i := 0; i < b.n; i++ {
		out[i] = b.data[(b.head+i)%b.capn]
	}
	return out
}

// Clear drops all items; capacity stays the same.
func (b *Buf) Clear() {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.head = 0
	b.n = 0
	for i := range b.data {
		b.data[i] = ""
	}
}

// Len returns the current number of items.
func (b *Buf) Len() int {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.n
}

// Cap returns the ring capacity.
func (b *Buf) Cap() int {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.capn
}

func (b *Buf) PushContext(ctx context.Context, v string) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	b.Push(v)
	return nil
}
