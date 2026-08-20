package service

import (
	"exam/pkg/eventpublisher"
	"reflect"
	"testing"
)

func TestScoreDeliveryRetriesEventWithoutRepeatingTransaction(t *testing.T) {
	s := newTestService()
	publisher := &eventpublisher.Publisher{FailFirst: true}
	result, err := s.DeliverScore("exam-graded", publisher)
	firstTransactionAttempts := s.ScoreTransactionAttempts()
	_, secondErr := s.DeliverScore("exam-graded", publisher)
	if err != nil || secondErr != nil || firstTransactionAttempts != 1 || s.ScoreTransactionAttempts() != 2 || s.ScoreWriteCount() != 1 || publisher.EventCount() != 1 || !reflect.DeepEqual(result.Audit, []string{"success"}) {
		t.Fatalf("err=%v second_err=%v first_tx_attempts=%d tx_attempts=%d writes=%d events=%d audit=%v", err, secondErr, firstTransactionAttempts, s.ScoreTransactionAttempts(), s.ScoreWriteCount(), publisher.EventCount(), result.Audit)
	}
}
