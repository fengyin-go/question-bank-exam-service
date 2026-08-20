package service

import "testing"

func TestRequestScopeDoesNotLeakAcrossReuse(t *testing.T) {
	s := newTestService()
	first := s.OpenRequest("alice", "school-a", "needs-extra-time")
	s.QueueAudit("audit-a", first)
	s.ReleaseRequest(first)

	second := s.OpenRequest("bob", "school-b", "")
	if err := s.FinishAudit("audit-a"); err != nil {
		t.Fatal(err)
	}
	audit, err := s.LastAudit()
	if err != nil {
		t.Fatal(err)
	}
	if second.Note != "" || audit.UserID != "alice" || audit.TenantID != "school-a" {
		t.Fatalf("reused request note=%q, delayed audit identity=%s/%s", second.Note, audit.UserID, audit.TenantID)
	}
}
