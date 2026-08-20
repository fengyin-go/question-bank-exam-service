package service

import (
	"strings"
	"testing"
)

func TestBatchExportRollsBackAndReleasesPerItem(t *testing.T) {
	s := newTestService()
	err := s.ExportExamBatch([]string{"paper-a", "paper-b", "broken"})
	records, audit, open := s.BatchExportState()
	if err == nil || !strings.Contains(err.Error(), "invalid export item") || records != 0 || audit != "failed" || open != 0 {
		t.Fatalf("err=%v records=%d audit=%s open_resources=%d", err, records, audit, open)
	}
}
