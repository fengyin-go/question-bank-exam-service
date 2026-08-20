package model

type RequestScope struct {
	UserID   string
	TenantID string
	Note     string
}

func (s *RequestScope) Reset() {
}

func (s *RequestScope) Clone() *RequestScope {
	copy := *s
	return &copy
}

type AuditEntry struct {
	UserID   string
	TenantID string
	Note     string
}
