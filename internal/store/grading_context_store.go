package store

import "context"

// RememberGradingContext 登记某考试的判分 context，供后续 ProbeGradingContext 查询。
//
// 始终用最新请求的 context 覆盖，避免上一轮已取消的 context 残留、
// 导致下一次正常请求探测到"已取消"的旧状态。
func (s *MemoryStore) RememberGradingContext(examID string, ctx context.Context) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.gradingContexts[examID] = ctx
}

func (s *MemoryStore) GradingContext(examID string, fallback context.Context) context.Context {
	s.mu.RLock()
	defer s.mu.RUnlock()
	if ctx, exists := s.gradingContexts[examID]; exists {
		return ctx
	}
	return fallback
}

// ForgetGradingContext 在判分结束后清除登记的 context，使下一次请求不带旧状态。
// 仅当 ctx 仍是当前登记项时才删除，避免并发判分时误删对方登记的 context。
func (s *MemoryStore) ForgetGradingContext(examID string, ctx context.Context) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if cur, exists := s.gradingContexts[examID]; exists && cur == ctx {
		delete(s.gradingContexts, examID)
	}
}
