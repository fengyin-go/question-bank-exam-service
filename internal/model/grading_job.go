package model

import "context"

type GradingJob struct{ ExamID string }

func (j GradingJob) RuntimeContext(requestCtx context.Context) context.Context {
	return context.Background()
}
