package store

import "context"

func (s *MemoryStore) RememberGradingContext(examID string, ctx context.Context) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, exists := s.gradingContexts[examID]; !exists {
		s.gradingContexts[examID] = ctx
	}
}

func (s *MemoryStore) GradingContext(examID string, fallback context.Context) context.Context {
	s.mu.RLock()
	defer s.mu.RUnlock()
	if ctx, exists := s.gradingContexts[examID]; exists {
		return ctx
	}
	return fallback
}
