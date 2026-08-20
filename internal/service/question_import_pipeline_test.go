package service

import (
	"strings"
	"testing"
	"time"
)

func TestQuestionImportWaitsForFailureAndStopsWorkers(t *testing.T) {
	s := newTestService()
	outcome, err := s.ImportQuestionBatch([]string{"valid", "broken"}, 1)
	time.Sleep(10 * time.Millisecond)
	active := s.ActiveQuestionImports()
	if outcome.Imported != 1 || err == nil || !strings.Contains(err.Error(), "invalid question") || active != 0 {
		t.Fatalf("imported=%d err=%v active_workers=%d", outcome.Imported, err, active)
	}
}
