package service

import "exam/internal/model"

func (s *Service) DeferredScoreTotal(snapshot *model.ScoreSnapshot, release <-chan struct{}) <-chan int {
	// Snapshot the values now, at enqueue time, not when the goroutine runs.
	// The report is "already queued" the moment this returns; a caller mutating
	// the source afterward must not change the eventual total.
	values := snapshot.Clone().Values
	result := make(chan int, 1)
	go func() {
		<-release
		total := 0
		for _, value := range values {
			total += value
		}
		result <- total
	}()
	return result
}
