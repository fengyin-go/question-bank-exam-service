package store

import "exam/internal/model"

// SetReportScores takes ownership of a copy so the caller's slice cannot
// backflow into the store when mutated later.
func (s *MemoryStore) SetReportScores(scores []int) {
	s.mu.Lock()
	defer s.mu.Unlock()
	dup := make([]int, len(scores))
	copy(dup, scores)
	s.reportScores = dup
}

// ReportScoreSnapshot returns an independent copy of the current scores, so a
// later UpdateReportScore (or any store mutation) does not alter a snapshot
// already handed out.
func (s *MemoryStore) ReportScoreSnapshot() *model.ScoreSnapshot {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return (&model.ScoreSnapshot{Values: s.reportScores}).Clone()
}

func (s *MemoryStore) UpdateReportScore(index, value int) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.reportScores[index] = value
}
