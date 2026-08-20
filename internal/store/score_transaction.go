package store

func (s *MemoryStore) ExecuteScoreTransaction(examID string, operation func() error) error {
	s.mu.Lock()
	s.scoreTxAttempts++
	s.scoreWrites = append(s.scoreWrites, examID)
	s.mu.Unlock()
	return operation()
}

func (s *MemoryStore) ScoreTransactionAttempts() int {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.scoreTxAttempts
}

func (s *MemoryStore) ScoreWriteCount() int {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return len(s.scoreWrites)
}
