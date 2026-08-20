package service

import (
	"testing"

	"exam/internal/model"
)

type sequenceGateway struct {
	errors []error
	calls  int
}

func (g *sequenceGateway) Send(string) error {
	err := g.errors[g.calls]
	g.calls++
	return err
}

func TestRejectedSubmissionStaysOutOfRetryWrites(t *testing.T) {
	s := newTestService()
	rejected := &sequenceGateway{errors: []error{&model.SubmissionError{Kind: "rejected", Msg: "exam closed"}, nil}}
	rejectedCalls, rejectedErr := s.DeliverSubmission("exam-rejected", rejected)
	temporary := &sequenceGateway{errors: []error{&model.SubmissionError{Kind: "temporary", Msg: "upstream busy"}, nil}}
	temporaryCalls, temporaryErr := s.DeliverSubmission("exam-retry", temporary)
	writes := s.SubmissionCount()
	if rejectedErr == nil || rejectedCalls != 1 || rejected.calls != 1 || temporaryErr != nil || temporaryCalls != 2 || writes != 1 {
		t.Fatalf("rejected_calls=%d rejected_gateway=%d rejected_err=%v temporary_calls=%d writes=%d temporary_err=%v", rejectedCalls, rejected.calls, rejectedErr, temporaryCalls, writes, temporaryErr)
	}
}
