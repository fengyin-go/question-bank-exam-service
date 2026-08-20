package store

import "exam/internal/config"

func (s *MemoryStore) SaveProctorSettings(settings *config.ProctorSettings) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.proctorSettings = settings
}

func (s *MemoryStore) GetProctorSettings() (*config.ProctorSettings, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	if s.proctorSettings == nil {
		return nil, ErrNotFound
	}
	return s.proctorSettings, nil
}
