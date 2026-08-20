package store

// ExecuteScoreTransaction 执行成绩落库与消息投递的事务，保证幂等：
//   - 成绩事务只做一次：同一考试重复进入只会写入一条成绩记录。
//   - 消息只补发：若该考试成绩已成功投递过，直接返回，不再重复发布。
//   - operation（消息发布）的失败不会回滚已写入的成绩，便于上层仅对消息重试。
//
// scoreTxAttempts 统计事务进入次数（每次调用 +1）。
func (s *MemoryStore) ExecuteScoreTransaction(examID string, operation func() error) error {
	s.mu.Lock()
	s.scoreTxAttempts++
	// 成绩事务幂等：同一考试只写一次成绩记录。
	if !s.scoreWritten[examID] {
		s.scoreWritten[examID] = true
		s.scoreWrites = append(s.scoreWrites, examID)
	}
	alreadyDelivered := s.scoreDelivered[examID]
	s.mu.Unlock()

	// 已成功投递过则跳过发布，避免重复发消息。
	if alreadyDelivered {
		return nil
	}
	if err := operation(); err != nil {
		return err
	}
	s.mu.Lock()
	s.scoreDelivered[examID] = true
	s.mu.Unlock()
	return nil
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
