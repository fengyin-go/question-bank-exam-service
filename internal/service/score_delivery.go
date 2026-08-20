package service

import (
	"exam/internal/model"
	"exam/pkg/eventpublisher"
)

func (s *Service) DeliverScore(examID string, publisher *eventpublisher.Publisher) (*model.ScoreDelivery, error) {
	result := &model.ScoreDelivery{}
	var err error
	for attempt := 0; attempt < 2; attempt++ {
		result.Record("success")
		err = s.store.ExecuteScoreTransaction(examID, func() error { return publisher.Publish(examID) })
		if err == nil {
			result.Record("success")
			return result, nil
		}
		result.Record("failed")
	}
	return result, err
}

func (s *Service) ScoreWriteCount() int          { return s.store.ScoreWriteCount() }
func (s *Service) ScoreTransactionAttempts() int { return s.store.ScoreTransactionAttempts() }
