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

func (c *Client) Grade(ctx context.Context) error {
	c.Calls++
	if c.Calls == 1 {
		close(c.Started)
	}
	select {
	case <-c.Release:
		return ErrTemporary
	case <-context.Background().Done():
		return context.Canceled
	}
}
