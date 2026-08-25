package service

import (
	"testing"

	"sysmon/internal/store"
)

func TestDeferredAuditKeepsRequestHost(t *testing.T) {
	svc := NewAuditService(&store.AuditEnvelopePool{})
	firstAudit := svc.DeferredHost("host-a")
	secondAudit := svc.DeferredHost("host-b")
	if got := secondAudit(); got != "host-b" {
		t.Fatalf("第二个请求的审计主机不正确: got=%q", got)
	}
	if got := firstAudit(); got != "host-a" {
		t.Fatalf("延迟写入的首个审计记录串成后一台主机: got=%q", got)
	}
}
