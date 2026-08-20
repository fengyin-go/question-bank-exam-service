package service

import (
	"testing"

	"exam/internal/store"
)

func TestFailedPackageBuildLeavesNoReadablePartialState(t *testing.T) {
	s := newTestService()
	if err := s.BuildPaperPackage("paper-a", []string{"q1", ""}); err == nil {
		t.Fatal("expected the first build to return an error")
	}
	pkg, readErr := s.ReadPaperPackage("paper-a")
	panicked := s.TouchPaperPackage("paper-a")
	if readErr != store.ErrNotFound || pkg != nil || panicked {
		t.Fatalf("partial=%+v read_err=%v second_read_panicked=%v", pkg, readErr, panicked)
	}
}
