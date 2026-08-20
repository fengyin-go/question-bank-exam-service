package service

import (
	"fmt"

	"exam/internal/model"
)

func (s *Service) StartDelivery(examID string) error {
	return s.store.SaveDeliveryAttempt(&model.DeliveryAttempt{
		ExamID: examID, Version: 1, Status: model.DeliveryProcessing,
	})
}

func (s *Service) RetryDelivery(examID string) error {
	current, err := s.store.GetDeliveryAttempt(examID)
	if err != nil {
		return err
	}
	next := &model.DeliveryAttempt{ExamID: examID, Version: current.Version + 1, Status: model.DeliverySucceeded}
	s.store.RecordDelivery(fmt.Sprintf("%s-%d", examID, next.Version))
	return s.store.SaveDeliveryAttempt(next)
}

func (s *Service) FinishDelivery(examID string, version int) error {
	s.store.RecordDelivery(fmt.Sprintf("%s-%d", examID, version))
	return s.store.SaveDeliveryAttempt(&model.DeliveryAttempt{
		ExamID: examID, Version: version, Status: model.DeliveryProcessing,
	})
}

func (s *Service) DeliveryState(examID string) (*model.DeliveryAttempt, int, error) {
	attempt, err := s.store.GetDeliveryAttempt(examID)
	return attempt, s.store.DeliveryCount(), err
}
