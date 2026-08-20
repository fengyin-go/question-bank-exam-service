package store

import (
	"exam/internal/model"
)

func (s *MemoryStore) CreateExam(e *model.Exam) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.exams[e.ID]; ok {
		return ErrConflict
	}
	s.exams[e.ID] = e
	return nil
}

func (s *MemoryStore) GetExam(id string) (*model.Exam, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	e, ok := s.exams[id]
	if !ok {
		return nil, ErrNotFound
	}
	return e, nil
}

func (s *MemoryStore) ListExams() []*model.Exam {
	s.mu.RLock()
	defer s.mu.RUnlock()
	list := make([]*model.Exam, 0, len(s.exams))
	for _, e := range s.exams {
		list = append(list, e)
	}
	return list
}

func (s *MemoryStore) UpdateExam(e *model.Exam) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.exams[e.ID]; !ok {
		return ErrNotFound
	}
	s.exams[e.ID] = e
	return nil
}

func (s *MemoryStore) DeleteExam(id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.exams[id]; !ok {
		return ErrNotFound
	}
	delete(s.exams, id)
	return nil
}

func (s *MemoryStore) ListExamsByUser(userID string) []*model.Exam {
	s.mu.RLock()
	defer s.mu.RUnlock()
	list := make([]*model.Exam, 0)
	for _, e := range s.exams {
		if e.UserID == userID {
			list = append(list, e)
		}
	}
	return list
}

func (s *MemoryStore) ListExamsByPaper(paperID string) []*model.Exam {
	s.mu.RLock()
	defer s.mu.RUnlock()
	list := make([]*model.Exam, 0)
	for _, e := range s.exams {
		if e.PaperID == paperID {
			list = append(list, e)
		}
	}
	return list
}
