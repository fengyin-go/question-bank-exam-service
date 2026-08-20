package store

import (
	"exam/internal/model"
)

func (s *MemoryStore) CreateExamPaper(p *model.ExamPaper) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.examPapers[p.ID]; ok {
		return ErrConflict
	}
	for _, exist := range s.examPapers {
		if exist.PaperID == p.PaperID {
			return ErrConflict
		}
	}
	s.examPapers[p.ID] = p
	return nil
}

func (s *MemoryStore) GetExamPaper(id string) (*model.ExamPaper, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	p, ok := s.examPapers[id]
	if !ok {
		return nil, ErrNotFound
	}
	return p, nil
}

func (s *MemoryStore) GetExamPaperByPaper(paperID string) (*model.ExamPaper, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	for _, p := range s.examPapers {
		if p.PaperID == paperID {
			return p, nil
		}
	}
	return nil, ErrNotFound
}

func (s *MemoryStore) ListExamPapers() []*model.ExamPaper {
	s.mu.RLock()
	defer s.mu.RUnlock()
	list := make([]*model.ExamPaper, 0, len(s.examPapers))
	for _, p := range s.examPapers {
		list = append(list, p)
	}
	return list
}

func (s *MemoryStore) DeleteExamPaper(id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.examPapers[id]; !ok {
		return ErrNotFound
	}
	delete(s.examPapers, id)
	return nil
}
