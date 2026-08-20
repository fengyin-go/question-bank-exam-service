package service

import "exam/internal/model"

type SubmissionGateway interface {
	Send(examID string) error
}

func (s *Service) DeliverSubmission(examID string, gateway SubmissionGateway) (int, error) {
	var finalErr error
	for attempt := 0; attempt < 2; attempt++ {
		finalErr = s.store.CommitSubmission(examID, func() error {
			return model.NormalizeSubmissionError(gateway.Send(examID))
		})
		if finalErr == nil {
			return attempt + 1, nil
		}
	}
	return 2, finalErr
}

func (s *Service) SubmissionCount() int { return s.store.SubmissionCount() }
