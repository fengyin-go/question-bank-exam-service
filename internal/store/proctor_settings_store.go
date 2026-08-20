package store

import "exam/internal/config"

func (s *MemoryStore) SaveProctorSettings(settings *config.ProctorSettings) {
	s.mu.Lock()
	defer s.mu.Unlock()
	// 存储深拷贝，避免外部引用后续修改串改存储值。
	s.proctorSettings = settings.Clone()
}

func (s *MemoryStore) GetProctorSettings() (*config.ProctorSettings, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	if s.proctorSettings == nil {
		return nil, ErrNotFound
	}
	// 返回深拷贝，避免调用方修改返回值时串改存储值。
	return s.proctorSettings.Clone(), nil
}
