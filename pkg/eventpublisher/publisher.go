package eventpublisher

import "errors"

var ErrUnavailable = errors.New("event publisher unavailable")

type Publisher struct {
	Attempts  int
	Events    []string
	FailFirst bool
}

func (p *Publisher) Publish(key string) error {
	p.Attempts++
	p.Events = append(p.Events, key)
	if p.FailFirst && p.Attempts == 1 {
		return ErrUnavailable
	}
	return nil
}

func (p *Publisher) EventCount() int { return len(p.Events) }
