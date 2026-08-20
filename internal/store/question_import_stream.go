package store

import "fmt"

func (s *MemoryStore) StreamQuestionImport(items []string, failAt int) (<-chan string, <-chan error) {
	results := make(chan string)
	errs := make(chan error)
	s.mu.Lock()
	s.activeImports++
	s.mu.Unlock()
	go func() {
		defer func() {
			s.mu.Lock()
			s.activeImports--
			s.mu.Unlock()
		}()
		for index, item := range items {
			if index == failAt {
				errs <- fmt.Errorf("invalid question at position %d", index)
				return
			}
			results <- item
		}
		close(results)
	}()
	return results, errs
}

func (s *MemoryStore) ActiveQuestionImports() int {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.activeImports
}
