package service

import (
	"sort"

	"exam/internal/model"
)

func (s *Service) GetScore(id string) (*model.Score, error) {
	return s.store.GetScore(id)
}

func (s *Service) GetScoreByExam(examID string) (*model.Score, error) {
	return s.store.GetScoreByExam(examID)
}

func (s *Service) ListScores(filter model.ScoreFilter, page, size int) ([]*model.Score, int, error) {
	all := s.store.ListScores()
	matched := make([]*model.Score, 0, len(all))
	for _, sc := range all {
		if filter.Match(sc) {
			matched = append(matched, sc)
		}
	}
	sort.Slice(matched, func(i, j int) bool {
		return matched[i].CreatedAt.After(matched[j].CreatedAt)
	})
	total := len(matched)
	start := (page - 1) * size
	if start >= total {
		return []*model.Score{}, total, nil
	}
	end := start + size
	if end > total {
		end = total
	}
	return matched[start:end], total, nil
}

// ScoreRanking 按成绩排行（降序）。
func (s *Service) ScoreRanking(paperID string, limit int) ([]*model.Score, error) {
	all := s.store.ListScores()
	matched := make([]*model.Score, 0, len(all))
	for _, sc := range all {
		if paperID == "" || sc.PaperID == paperID {
			matched = append(matched, sc)
		}
	}
	sort.Slice(matched, func(i, j int) bool {
		if matched[i].TotalScore == matched[j].TotalScore {
			return matched[i].GradedAt.Before(matched[j].GradedAt)
		}
		return matched[i].TotalScore > matched[j].TotalScore
	})
	if limit > 0 && limit < len(matched) {
		matched = matched[:limit]
	}
	return matched, nil
}
