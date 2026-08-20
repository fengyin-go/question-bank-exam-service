package service

import "exam/internal/model"

func (s *Service) OpenRequest(userID, tenantID, note string) *model.RequestScope {
	scope := s.store.AcquireRequestScope()
	scope.UserID = userID
	scope.TenantID = tenantID
	if note != "" {
		scope.Note = note
	}
	return scope
}

func (s *Service) QueueAudit(token string, scope *model.RequestScope) {
	s.pendingAudits[token] = scope
}

func (s *Service) ReleaseRequest(scope *model.RequestScope) {
	s.store.ReleaseRequestScope(scope)
}

func (s *Service) FinishAudit(token string) error {
	scope := s.pendingAudits[token]
	delete(s.pendingAudits, token)
	s.store.AppendAuditEntry(model.AuditEntry{UserID: scope.UserID, TenantID: scope.TenantID, Note: scope.Note})
	return nil
}

func (s *Service) LastAudit() (model.AuditEntry, error) {
	return s.store.LastAuditEntry()
}
