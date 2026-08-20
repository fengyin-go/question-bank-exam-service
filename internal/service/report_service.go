package service

import (
	"sort"

	"exam/internal/model"
)

// ScoreBucket 成绩区间统计。
type ScoreBucket struct {
	Label string `json:"label"`
	Count int    `json:"count"`
}

// ScoreReport 成绩分布报表。
type ScoreReport struct {
	PaperID      string        `json:"paper_id"`
	TotalCount   int           `json:"total_count"`
	AverageScore float64       `json:"average_score"`
	MaxScore     int           `json:"max_score"`
	MinScore     int           `json:"min_score"`
	PassCount    int           `json:"pass_count"`
	PassRate     float64       `json:"pass_rate"`
	Buckets      []ScoreBucket `json:"buckets"`
	TopN         []*model.Score `json:"top_n"`
}

// scoreBuckets 将成绩按十分位区间分组。
func scoreBuckets(scores []*model.Score) []ScoreBucket {
	counts := map[int]int{
		0: 0, 1: 0, 2: 0, 3: 0, 4: 0, 5: 0, 6: 0, 7: 0, 8: 0, 9: 0, 10: 0,
	}
	for _, sc := range scores {
		percent := 0
		if sc.MaxScore > 0 {
			percent = int(float64(sc.TotalScore) / float64(sc.MaxScore) * 10)
		}
		if percent > 10 {
			percent = 10
		}
		counts[percent]++
	}
	labels := []string{"0-9%", "10-19%", "20-29%", "30-39%", "40-49%",
		"50-59%", "60-69%", "70-79%", "80-89%", "90-99%", "100%"}
	buckets := make([]ScoreBucket, 0, len(labels))
	for i, label := range labels {
		buckets = append(buckets, ScoreBucket{Label: label, Count: counts[i]})
	}
	return buckets
}

// GenerateScoreReport 生成某试卷的成绩报表。
func (s *Service) GenerateScoreReport(paperID string, topN int) (*ScoreReport, error) {
	if paperID == "" {
		return nil, model.NewValidationError("paper_id", "试卷 ID 不能为空")
	}
	if _, err := s.store.GetPaper(paperID); err != nil {
		return nil, err
	}
	all := s.store.ListScores()
	matched := make([]*model.Score, 0)
	for _, sc := range all {
		if sc.PaperID == paperID {
			matched = append(matched, sc)
		}
	}
	if len(matched) == 0 {
		return &ScoreReport{PaperID: paperID, Buckets: scoreBuckets(nil)}, nil
	}
	total := 0
	max := matched[0].TotalScore
	min := matched[0].TotalScore
	passCount := 0
	for _, sc := range matched {
		total += sc.TotalScore
		if sc.TotalScore > max {
			max = sc.TotalScore
		}
		if sc.TotalScore < min {
			min = sc.TotalScore
		}
		if sc.Passed {
			passCount++
		}
	}
	sort.Slice(matched, func(i, j int) bool {
		if matched[i].TotalScore == matched[j].TotalScore {
			return matched[i].GradedAt.Before(matched[j].GradedAt)
		}
		return matched[i].TotalScore > matched[j].TotalScore
	})
	limit := topN
	if limit <= 0 {
		limit = 10
	}
	if limit > len(matched) {
		limit = len(matched)
	}
	return &ScoreReport{
		PaperID:      paperID,
		TotalCount:   len(matched),
		AverageScore: round(float64(total)/float64(len(matched)), 2),
		MaxScore:     max,
		MinScore:     min,
		PassCount:    passCount,
		PassRate:     round(float64(passCount)/float64(len(matched))*100, 2),
		Buckets:      scoreBuckets(matched),
		TopN:         matched[:limit],
	}, nil
}

// GlobalStats 全局统计。
type GlobalStats struct {
	UserCount     int `json:"user_count"`
	BankCount     int `json:"bank_count"`
	QuestionCount int `json:"question_count"`
	PaperCount    int `json:"paper_count"`
	ExamCount     int `json:"exam_count"`
	ScoreCount    int `json:"score_count"`
}

func (s *Service) GlobalStats() *GlobalStats {
	return &GlobalStats{
		UserCount:     len(s.store.ListUsers()),
		BankCount:     len(s.store.ListBanks()),
		QuestionCount: len(s.store.ListQuestions()),
		PaperCount:    len(s.store.ListPapers()),
		ExamCount:     len(s.store.ListExams()),
		ScoreCount:    len(s.store.ListScores()),
	}
}

// UserScoreSummary 单个用户的成绩汇总。
type UserScoreSummary struct {
	UserID       string  `json:"user_id"`
	Username     string  `json:"username"`
	ExamCount    int     `json:"exam_count"`
	AverageScore float64 `json:"average_score"`
	MaxScore     int     `json:"max_score"`
	PassCount    int     `json:"pass_count"`
	PassRate     float64 `json:"pass_rate"`
	TotalSum     int     `json:"-"`
}

// UserScoreReport 按用户维度聚合的成绩报表（从高到低排序）。
type UserScoreReport struct {
	Items []*UserScoreSummary `json:"items"`
}

// GenerateUserReport 生成全部已产生成绩用户的汇总报表。
func (s *Service) GenerateUserReport() (*UserScoreReport, error) {
	byUser := make(map[string]*UserScoreSummary)
	order := make([]string, 0)
	for _, sc := range s.store.ListScores() {
		sum, ok := byUser[sc.UserID]
		if !ok {
			u, err := s.store.GetUser(sc.UserID)
			username := ""
			if err == nil {
				username = u.Username
			}
			sum = &UserScoreSummary{UserID: sc.UserID, Username: username}
			byUser[sc.UserID] = sum
			order = append(order, sc.UserID)
		}
		sum.ExamCount++
		sum.TotalSum += sc.TotalScore
		if sc.TotalScore > sum.MaxScore {
			sum.MaxScore = sc.TotalScore
		}
		if sc.Passed {
			sum.PassCount++
		}
	}
	items := make([]*UserScoreSummary, 0, len(order))
	for _, uid := range order {
		sum := byUser[uid]
		if sum.ExamCount > 0 {
			sum.AverageScore = round(float64(sum.TotalSum)/float64(sum.ExamCount), 2)
			sum.PassRate = round(float64(sum.PassCount)/float64(sum.ExamCount)*100, 2)
		}
		items = append(items, sum)
	}
	sort.Slice(items, func(i, j int) bool {
		return items[i].AverageScore > items[j].AverageScore
	})
	return &UserScoreReport{Items: items}, nil
}

// PaperReport 按试卷维度聚合成绩。
type PaperReport struct {
	PaperID      string  `json:"paper_id"`
	Name         string  `json:"name"`
	ExamCount    int     `json:"exam_count"`
	AverageScore float64 `json:"average_score"`
	MaxScore     int     `json:"max_score"`
	PassCount    int     `json:"pass_count"`
	PassRate     float64 `json:"pass_rate"`
	TotalSum     int     `json:"-"`
}

// PaperReportList 全部试卷的成绩汇总。
type PaperReportList struct {
	Items []*PaperReport `json:"items"`
}

// GeneratePaperReport 汇总所有试卷的成绩分布（按平均分降序）。
func (s *Service) GeneratePaperReport() (*PaperReportList, error) {
	byPaper := make(map[string]*PaperReport)
	order := make([]string, 0)
	for _, sc := range s.store.ListScores() {
		report, ok := byPaper[sc.PaperID]
		if !ok {
			name := ""
			if p, err := s.store.GetPaper(sc.PaperID); err == nil {
				name = p.Name
			}
			report = &PaperReport{PaperID: sc.PaperID, Name: name}
			byPaper[sc.PaperID] = report
			order = append(order, sc.PaperID)
		}
		report.ExamCount++
		report.TotalSum += sc.TotalScore
		if sc.TotalScore > report.MaxScore {
			report.MaxScore = sc.TotalScore
		}
		if sc.Passed {
			report.PassCount++
		}
	}
	items := make([]*PaperReport, 0, len(order))
	for _, pid := range order {
		r := byPaper[pid]
		if r.ExamCount > 0 {
			r.AverageScore = round(float64(r.TotalSum)/float64(r.ExamCount), 2)
			r.PassRate = round(float64(r.PassCount)/float64(r.ExamCount)*100, 2)
		}
		items = append(items, r)
	}
	sort.Slice(items, func(i, j int) bool {
		return items[i].AverageScore > items[j].AverageScore
	})
	return &PaperReportList{Items: items}, nil
}
