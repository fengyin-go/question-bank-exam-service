package service

import (
	"context"
	"errors"
	"testing"
	"time"

	"exam/pkg/examclient"
)

func TestGradingCancellationStopsRetriesAndDoesNotPolluteNextRequest(t *testing.T) {
	s := newTestService()
	ctx, cancel := context.WithCancel(context.Background())
	client := &examclient.Client{Started: make(chan struct{}), Release: make(chan struct{})}
	result := make(chan error, 1)
	go func() { result <- s.DispatchGrading(ctx, "exam-a", client) }()
	<-client.Started
	cancel()
	returnedBeforeRelease := false
	var dispatchErr error
	select {
	case dispatchErr = <-result:
		returnedBeforeRelease = true
	case <-time.After(15 * time.Millisecond):
		close(client.Release)
		dispatchErr = <-result
	}
	nextErr := s.ProbeGradingContext(context.Background(), "exam-a")
	if !returnedBeforeRelease || !errors.Is(dispatchErr, context.Canceled) || client.Calls != 1 || nextErr != nil {
		t.Fatalf("early=%v dispatch_err=%v calls=%d next_err=%v", returnedBeforeRelease, dispatchErr, client.Calls, nextErr)
	}
}
