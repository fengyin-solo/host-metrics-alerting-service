package service

import "sysmon/internal/store"

type AuditService struct {
	pool *store.AuditEnvelopePool
}

func NewAuditService(pool *store.AuditEnvelopePool) *AuditService {
	return &AuditService{pool: pool}
}

// DeferredHost 记录 host 并返回延迟回调。
// envelope 在回调被实际调用（审计落地）时才读取 host 并归还池，
// 因此即便落地前另一请求已复用池，也不会把本回调的主机串成后到的 host。
func (s *AuditService) DeferredHost(host string) func() string {
	envelope := s.pool.Acquire()
	envelope.Host = host
	var released bool
	return func() string {
		h := envelope.Host
		if !released {
			released = true
			s.pool.Release(envelope)
		}
		return h
	}
}
