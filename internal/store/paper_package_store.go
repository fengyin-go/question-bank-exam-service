package store

import "exam/internal/model"

func (s *MemoryStore) SavePaperPackage(pkg *model.PaperPackage) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.packages[pkg.PaperID] = pkg
	return nil
}

func (s *MemoryStore) GetPaperPackage(paperID string) (*model.PaperPackage, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	pkg, ok := s.packages[paperID]
	if !ok {
		return nil, ErrNotFound
	}
	return pkg, nil
}
