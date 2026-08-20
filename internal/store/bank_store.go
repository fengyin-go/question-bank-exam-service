package store

import (
	"exam/internal/model"
)

func (s *MemoryStore) CreateBank(b *model.Bank) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.banks[b.ID]; ok {
		return ErrConflict
	}
	s.banks[b.ID] = b
	return nil
}

func (s *MemoryStore) GetBank(id string) (*model.Bank, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	b, ok := s.banks[id]
	if !ok {
		return nil, ErrNotFound
	}
	return b, nil
}

func (s *MemoryStore) ListBanks() []*model.Bank {
	s.mu.RLock()
	defer s.mu.RUnlock()
	list := make([]*model.Bank, 0, len(s.banks))
	for _, b := range s.banks {
		list = append(list, b)
	}
	return list
}

func (s *MemoryStore) UpdateBank(b *model.Bank) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.banks[b.ID]; !ok {
		return ErrNotFound
	}
	s.banks[b.ID] = b
	return nil
}

func (s *MemoryStore) DeleteBank(id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.banks[id]; !ok {
		return ErrNotFound
	}
	delete(s.banks, id)
	return nil
}
