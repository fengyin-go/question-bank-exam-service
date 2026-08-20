package eventpublisher

import "errors"

var ErrUnavailable = errors.New("event publisher unavailable")

type Publisher struct {
	Attempts  int
	Events    []string
	FailFirst bool
}

// Publish 投递一次事件。Attempts 统计所有尝试（含失败），
// Events 只记录投递成功的消息——失败不视为已发布事件。
func (p *Publisher) Publish(key string) error {
	p.Attempts++
	if p.FailFirst && p.Attempts == 1 {
		return ErrUnavailable
	}
	p.Events = append(p.Events, key)
	return nil
}

func (p *Publisher) EventCount() int { return len(p.Events) }
