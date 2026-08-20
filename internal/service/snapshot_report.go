package service

import "exam/internal/model"

func (s *Service) DeferredScoreTotal(snapshot *model.ScoreSnapshot, release <-chan struct{}) <-chan int {
	result := make(chan int, 1)
	go func() {
		<-release
		total := 0
		for _, value := range snapshot.Values {
			total += value
		}
		result <- total
	}()
	return result
}
