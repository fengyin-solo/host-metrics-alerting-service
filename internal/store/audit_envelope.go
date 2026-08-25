package store

import "sync"

type AuditEnvelope struct {
	Host string
}

type AuditEnvelopePool struct {
	mu   sync.Mutex
	slot *AuditEnvelope
}

func NewAuditEnvelopePool() *AuditEnvelopePool {
	return &AuditEnvelopePool{}
}

func (p *AuditEnvelopePool) Acquire() *AuditEnvelope {
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.slot == nil {
		return &AuditEnvelope{}
	}
	envelope := p.slot
	p.slot = nil
	return envelope
}

func (p *AuditEnvelopePool) Release(envelope *AuditEnvelope) {
	p.mu.Lock()
	p.slot = envelope
	p.mu.Unlock()
}
