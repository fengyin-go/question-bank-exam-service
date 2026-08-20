package store

import "exam/internal/model"

func (s *MemoryStore) AcquireRequestScope() *model.RequestScope {
	s.mu.Lock()
	defer s.mu.Unlock()
	if len(s.requestScopes) == 0 {
		return &model.RequestScope{}
	}
	last := len(s.requestScopes) - 1
	scope := s.requestScopes[last]
	s.requestScopes = s.requestScopes[:last]
	return scope
}

func (s *MemoryStore) ReleaseRequestScope(scope *model.RequestScope) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.requestScopes = append(s.requestScopes, scope)
}

func (s *MemoryStore) AppendAuditEntry(entry model.AuditEntry) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.auditEntries = append(s.auditEntries, entry)
}

func (s *MemoryStore) LastAuditEntry() (model.AuditEntry, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	if len(s.auditEntries) == 0 {
		return model.AuditEntry{}, ErrNotFound
	}
	return s.auditEntries[len(s.auditEntries)-1], nil
}
