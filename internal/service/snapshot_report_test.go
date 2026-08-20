package service

import (
	"exam/internal/model"
	"exam/pkg/reportcache"
	"testing"
)

func TestScoreSnapshotsRemainStableAcrossAsyncAndCacheBoundaries(t *testing.T) {
	s := newTestService()
	original := &model.ScoreSnapshot{Values: []int{70, 60}}
	cloned := original.Clone()
	original.Values[0] = 0

	s.store.SetReportScores([]int{80, 90})
	stored := s.store.ReportScoreSnapshot()
	s.store.UpdateReportScore(0, 10)

	cache := reportcache.New()
	cacheSource := &model.ScoreSnapshot{Values: []int{50, 40}}
	cache.Put("exam-a", cacheSource)
	cacheSource.Values[0] = 0
	firstRead := cache.Get("exam-a")
	firstRead.Values[1] = 0
	secondRead := cache.Get("exam-a")

	release := make(chan struct{})
	asyncSource := &model.ScoreSnapshot{Values: []int{30, 20}}
	totalResult := s.DeferredScoreTotal(asyncSource, release)
	asyncSource.Values[0] = 0
	close(release)
	total := <-totalResult

	if cloned.Values[0] != 70 || stored.Values[0] != 80 || secondRead.Values[0] != 50 || secondRead.Values[1] != 40 || total != 50 {
		t.Fatalf("clone=%v store=%v cache=%v async_total=%d", cloned.Values, stored.Values, secondRead.Values, total)
	}
}
