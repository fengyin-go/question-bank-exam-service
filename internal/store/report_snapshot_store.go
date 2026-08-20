package store

import "exam/internal/model"

func (s *MemoryStore) SetReportScores(scores []int) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.reportScores = scores
}

func (s *MemoryStore) ReportScoreSnapshot() *model.ScoreSnapshot {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return &model.ScoreSnapshot{Values: s.reportScores}
}

func (s *MemoryStore) UpdateReportScore(index, value int) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.reportScores[index] = value
}
