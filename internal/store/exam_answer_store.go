package store

import (
	"exam/internal/model"
)

func (s *MemoryStore) CreateExamAnswer(a *model.ExamAnswer) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.examAnswer[a.ID]; ok {
		return ErrConflict
	}
	s.examAnswer[a.ID] = a
	return nil
}

func (s *MemoryStore) GetExamAnswer(id string) (*model.ExamAnswer, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	a, ok := s.examAnswer[id]
	if !ok {
		return nil, ErrNotFound
	}
	return a, nil
}

func (s *MemoryStore) ListExamAnswers() []*model.ExamAnswer {
	s.mu.RLock()
	defer s.mu.RUnlock()
	list := make([]*model.ExamAnswer, 0, len(s.examAnswer))
	for _, a := range s.examAnswer {
		list = append(list, a)
	}
	return list
}

func (s *MemoryStore) DeleteExamAnswer(id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.examAnswer[id]; !ok {
		return ErrNotFound
	}
	delete(s.examAnswer, id)
	return nil
}

func (s *MemoryStore) ListExamAnswersByExam(examID string) []*model.ExamAnswer {
	s.mu.RLock()
	defer s.mu.RUnlock()
	list := make([]*model.ExamAnswer, 0)
	for _, a := range s.examAnswer {
		if a.ExamID == examID {
			list = append(list, a)
		}
	}
	return list
}

func (s *MemoryStore) CountCorrectAnswersByExam(examID string) int {
	s.mu.RLock()
	defer s.mu.RUnlock()
	count := 0
	for _, a := range s.examAnswer {
		if a.ExamID == examID && a.Correct {
			count++
		}
	}
	return count
}
