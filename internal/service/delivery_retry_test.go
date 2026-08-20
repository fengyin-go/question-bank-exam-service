package service

import (
	"testing"

	"exam/internal/model"
)

func TestStaleAttemptCannotReplaceNewestOutcome(t *testing.T) {
	s := newTestService()
	if err := s.StartDelivery("exam-delayed"); err != nil {
		t.Fatal(err)
	}
	if err := s.RetryDelivery("exam-delayed"); err != nil {
		t.Fatal(err)
	}
	if err := s.FinishDelivery("exam-delayed", 1); err != nil {
		t.Fatal(err)
	}
	state, effects, err := s.DeliveryState("exam-delayed")
	if err != nil {
		t.Fatal(err)
	}
	if effects != 1 {
		t.Fatalf("delivery side effect ran %d times, want 1", effects)
	}
	if state.Version != 2 || state.Status != model.DeliverySucceeded {
		t.Fatalf("query returned version=%d status=%s, want version=2 status=succeeded", state.Version, state.Status)
	}
}
