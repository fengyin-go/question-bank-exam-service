package service

import (
	"sync"

	"exam/internal/model"
)

func (s *Service) ImportQuestionBatch(items []string, failAt int) (model.ImportOutcome, error) {
	results, _ := s.store.StreamQuestionImport(items, failAt)
	var wg sync.WaitGroup
	ready := make(chan struct{})
	release := make(chan struct{})
	imported := 0
	go func() {
		close(ready)
		<-release
		wg.Add(1)
		defer wg.Done()
		for range results {
			imported++
		}
	}()
	<-ready
	finished := make(chan struct{})
	go func() {
		wg.Wait()
		close(finished)
	}()
	<-finished
	close(release)
	return model.ResolveImport(imported, nil)
}

func (s *Service) ActiveQuestionImports() int {
	return s.store.ActiveQuestionImports()
}
