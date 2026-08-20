package model

import (
	"time"
)

// Score 成绩记录。
type Score struct {
	ID         string    `json:"id"`
	ExamID     string    `json:"exam_id"`
	UserID     string    `json:"user_id"`
	PaperID    string    `json:"paper_id"`
	TotalScore int       `json:"total_score"`
	MaxScore   int       `json:"max_score"`
	Percentage float64   `json:"percentage"`
	Passed     bool      `json:"passed"`
	GradedAt   time.Time `json:"graded_at"`
	CreatedAt  time.Time `json:"created_at"`
}

func (s *Score) Validate() error {
	if s.ExamID == "" {
		return NewValidationError("exam_id", "考试记录不能为空")
	}
	if s.UserID == "" {
		return NewValidationError("user_id", "考生不能为空")
	}
	if s.PaperID == "" {
		return NewValidationError("paper_id", "试卷不能为空")
	}
	if s.MaxScore <= 0 {
		return NewValidationError("max_score", "满分必须大于 0")
	}
	if s.TotalScore < 0 {
		return NewValidationError("total_score", "得分不能为负")
	}
	if s.TotalScore > s.MaxScore {
		return NewValidationError("total_score", "得分不能超过满分")
	}
	return nil
}

// ScoreFilter 成绩筛选条件。
type ScoreFilter struct {
	UserID  string
	PaperID string
	Passed  *bool
}

func (f ScoreFilter) Match(s *Score) bool {
	if f.UserID != "" && s.UserID != f.UserID {
		return false
	}
	if f.PaperID != "" && s.PaperID != f.PaperID {
		return false
	}
	if f.Passed != nil && s.Passed != *f.Passed {
		return false
	}
	return true
}
