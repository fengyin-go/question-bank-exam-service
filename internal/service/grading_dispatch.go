package service

import (
	"context"
	"errors"

	"exam/internal/model"
	"exam/pkg/examclient"
)

// DispatchGrading 调用下游判分服务，最多重试 3 次。
//
// 请求超时/取消时必须立即停止重试（不再继续打下游三次），
// 并在结束时清除登记的判分 context，使下一次同场考试的正常请求不带旧状态。
func (s *Service) DispatchGrading(ctx context.Context, examID string, client *examclient.Client) error {
	s.store.RememberGradingContext(examID, ctx)
	defer s.store.ForgetGradingContext(examID, ctx)
	effective := (model.GradingJob{ExamID: examID}).RuntimeContext(ctx)
	var err error
	for attempt := 0; attempt < 3; attempt++ {
		err = client.Grade(effective)
		if err == nil {
			return nil
		}
		// 请求被取消或超时：立刻停止重试，避免继续占用下游。
		if errors.Is(err, context.Canceled) || errors.Is(err, context.DeadlineExceeded) {
			return err
		}
	}
	return err
}

func (s *Service) ProbeGradingContext(ctx context.Context, examID string) error {
	return s.store.GradingContext(examID, ctx).Err()
}
