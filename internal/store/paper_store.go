package store

import (
	"exam/internal/model"
)

func (s *MemoryStore) CreatePaper(p *model.Paper) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.papers[p.ID]; ok {
		return ErrConflict
	}
	s.papers[p.ID] = p
	return nil
}

func (s *MemoryStore) GetPaper(id string) (*model.Paper, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	p, ok := s.papers[id]
	if !ok {
		return nil, ErrNotFound
	}
	return p, nil
}

func (s *MemoryStore) ListPapers() []*model.Paper {
	s.mu.RLock()
	defer s.mu.RUnlock()
	list := make([]*model.Paper, 0, len(s.papers))
	for _, p := range s.papers {
		list = append(list, p)
	}
	return list
}

func (s *MemoryStore) UpdatePaper(p *model.Paper) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.papers[p.ID]; !ok {
		return ErrNotFound
	}
	s.papers[p.ID] = p
	return nil
}

func (s *MemoryStore) DeletePaper(id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.papers[id]; !ok {
		return ErrNotFound
	}
	delete(s.papers, id)
	return nil
}
