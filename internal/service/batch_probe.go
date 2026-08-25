package service

import "sysmon/internal/store"

type BatchProber struct {
	pool *store.ProbeLeasePool
}

func NewBatchProber(pool *store.ProbeLeasePool) *BatchProber {
	return &BatchProber{pool: pool}
}

func (p *BatchProber) Probe(hosts []string) (int, error) {
	completed := 0
	for range hosts {
		if err := p.pool.Acquire(); err != nil {
			return completed, err
		}
		defer p.pool.Release()
		completed++
	}
	return completed, nil
}
