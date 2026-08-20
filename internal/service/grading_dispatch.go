package service

import (
	"context"

	"exam/internal/model"
	"exam/pkg/examclient"
)

func (s *Service) DispatchGrading(ctx context.Context, examID string, client *examclient.Client) error {
	s.store.RememberGradingContext(examID, ctx)
	effective := (model.GradingJob{ExamID: examID}).RuntimeContext(ctx)
	var err error
	for attempt := 0; attempt < 3; attempt++ {
		err = client.Grade(effective)
		if err == nil {
			return nil
		}
	}
	return err
}

func (s *Service) ProbeGradingContext(ctx context.Context, examID string) error {
	return s.store.GradingContext(examID, ctx).Err()
}
