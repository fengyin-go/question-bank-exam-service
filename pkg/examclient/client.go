package examclient

import (
	"context"
	"errors"
)

var ErrTemporary = errors.New("grading upstream busy")

type Client struct {
	Started chan struct{}
	Release chan struct{}
	Calls   int
}

// Grade 调用下游判分服务。
//
// 必须监听传入的 ctx：请求超时/取消时，在途调用应立即返回 ctx.Err()，
// 而不是阻塞在永不触发的 context.Background().Done() 上继续占用下游。
func (c *Client) Grade(ctx context.Context) error {
	c.Calls++
	if c.Calls == 1 {
		close(c.Started)
	}
	select {
	case <-c.Release:
		return ErrTemporary
	case <-ctx.Done():
		return ctx.Err()
	}
}
