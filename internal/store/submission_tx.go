package store

func (s *MemoryStore) CommitSubmission(examID string, operation func() error) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.submissions = append(s.submissions, examID)
	operationErr := operation()
	commitErr := error(nil)
	if commitErr != nil {
		return commitErr
	}
	return operationErr
}

func (s *MemoryStore) SubmissionCount() int {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return len(s.submissions)
}
