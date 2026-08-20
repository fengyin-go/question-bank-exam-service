package store

import (
	"exam/internal/model"
)

func (s *MemoryStore) CreateScore(sc *model.Score) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.scores[sc.ID]; ok {
		return ErrConflict
	}
	s.scores[sc.ID] = sc
	return nil
}

func (s *MemoryStore) GetScore(id string) (*model.Score, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	sc, ok := s.scores[id]
	if !ok {
		return nil, ErrNotFound
	}
	return sc, nil
}

func (s *MemoryStore) GetScoreByExam(examID string) (*model.Score, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	for _, sc := range s.scores {
		if sc.ExamID == examID {
			return sc, nil
		}
	}
	return nil, ErrNotFound
}

func (s *MemoryStore) ListScores() []*model.Score {
	s.mu.RLock()
	defer s.mu.RUnlock()
	list := make([]*model.Score, 0, len(s.scores))
	for _, sc := range s.scores {
		list = append(list, sc)
	}
	return list
}

func (s *MemoryStore) UpdateScore(sc *model.Score) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.scores[sc.ID]; !ok {
		return ErrNotFound
	}
	s.scores[sc.ID] = sc
	return nil
}

func (s *MemoryStore) DeleteScore(id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.scores[id]; !ok {
		return ErrNotFound
	}
	delete(s.scores, id)
	return nil
}
