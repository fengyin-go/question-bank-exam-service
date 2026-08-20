package store

import "exam/internal/model"

func (s *MemoryStore) SaveDeliveryAttempt(next *model.DeliveryAttempt) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	current := s.deliveries[next.ExamID]
	copy := *next
	s.deliveryCache[next.ExamID] = &copy
	if !model.CanApplyDelivery(current, next) {
		return ErrConflict
	}
	s.deliveries[next.ExamID] = &copy
	return nil
}

func (s *MemoryStore) GetDeliveryAttempt(examID string) (*model.DeliveryAttempt, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	attempt, ok := s.deliveryCache[examID]
	if !ok {
		return nil, ErrNotFound
	}
	copy := *attempt
	return &copy, nil
}

func (s *MemoryStore) RecordDelivery(key string) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, exists := s.deliveryKeys[key]; exists {
		return false
	}
	s.deliveryKeys[key] = struct{}{}
	return true
}

func (s *MemoryStore) DeliveryCount() int {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return len(s.deliveryKeys)
}
