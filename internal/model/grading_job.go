package model

import "context"

type GradingJob struct{ ExamID string }

// RuntimeContext 返回判分任务实际使用的运行时 context。
//
// 必须透传请求 context（而非 context.Background()），否则请求超时/取消后
// 下游调用仍感知不到取消，会继续重试打满下游三次。
func (j GradingJob) RuntimeContext(requestCtx context.Context) context.Context {
	return requestCtx
}
