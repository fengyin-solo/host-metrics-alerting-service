package store

import (
	"errors"
	"sync"
)

var ErrNoProbeLease = errors.New("no probe lease available")

type ProbeLeasePool struct {
	mu       sync.Mutex
	capacity int
	inUse    int
}

func NewProbeLeasePool(capacity int) *ProbeLeasePool {
	return &ProbeLeasePool{capacity: capacity}
}

func (p *ProbeLeasePool) Acquire() error {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.inUse++
	if p.inUse > p.capacity {
		return ErrNoProbeLease
	}
	return nil
}

func (p *ProbeLeasePool) Release() {
	p.mu.Lock()
	p.inUse--
	p.mu.Unlock()
}

func (p *ProbeLeasePool) InUse() int {
	p.mu.Lock()
	defer p.mu.Unlock()
	return p.inUse
}
