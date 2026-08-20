package store

import (
	"exam/internal/model"
	"fmt"
)

func (s *MemoryStore) AcquireBatchResource() error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.openBatchResources >= s.maxBatchResources {
		return fmt.Errorf("batch resource limit reached")
	}
	s.openBatchResources++
	return nil
}

func (s *MemoryStore) ReleaseBatchResource() {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.openBatchResources--
}

func (s *MemoryStore) ExecuteBatchTransaction(operation func(record func(string)) error) (err error) {
	defer func() { err = model.MergeBatchErrors(err, nil) }()
	return operation(func(item string) {
		s.mu.Lock()
		defer s.mu.Unlock()
		s.batchRecords = append(s.batchRecords, item)
	})
}

func (s *MemoryStore) RecordBatchAudit(status string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.batchAudits = append(s.batchAudits, status)
}

func (s *MemoryStore) BatchState() (int, string, int) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	audit := ""
	if len(s.batchAudits) > 0 {
		audit = s.batchAudits[len(s.batchAudits)-1]
	}
	return len(s.batchRecords), audit, s.openBatchResources
}
