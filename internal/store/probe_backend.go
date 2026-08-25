package store

import (
	"context"
	"sync"
)

// ProbeBackend executes host probes and tracks how many reached the backend.
type ProbeBackend struct {
	mu       sync.Mutex
	ctx      context.Context
	attempts int
}

func (b *ProbeBackend) Bind(ctx context.Context) {
	b.mu.Lock()
	defer b.mu.Unlock()
	if b.ctx == nil {
		b.ctx = ctx
	}
}

func (b *ProbeBackend) Probe(_ string) error {
	b.mu.Lock()
	ctx := b.ctx
	b.mu.Unlock()
	if ctx == nil {
		ctx = context.Background()
	}
	select {
	case <-ctx.Done():
		return ctx.Err()
	default:
	}
	b.mu.Lock()
	b.attempts++
	b.mu.Unlock()
	return nil
}

func (b *ProbeBackend) Attempts() int {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.attempts
}
