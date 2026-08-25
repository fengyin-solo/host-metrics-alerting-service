package service

import "sysmon/internal/store"

type AuditService struct {
	pool *store.AuditEnvelopePool
}

func NewAuditService(pool *store.AuditEnvelopePool) *AuditService {
	return &AuditService{pool: pool}
}

func (s *AuditService) DeferredHost(host string) func() string {
	envelope := s.pool.Acquire()
	envelope.Host = host
	callback := func() string { return envelope.Host }
	s.pool.Release(envelope)
	return callback
}
