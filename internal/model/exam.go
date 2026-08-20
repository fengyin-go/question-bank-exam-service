package model

import (
	"strings"
	"time"
)

const (
	ExamNotStarted = "not_started"
	ExamInProgress = "in_progress"
	ExamSubmitted  = "submitted"
	ExamGraded     = "graded"
)

var examTransitions = map[string]map[string]bool{
	ExamNotStarted: {ExamInProgress: true},
	ExamInProgress: {ExamSubmitted: true},
	ExamSubmitted:  {ExamGraded: true},
	ExamGraded:     {},
}

// CanTransitionExam 判断考试状态 from 能否流转到 to。
func CanTransitionExam(from, to string) bool {
	if m, ok := examTransitions[from]; ok {
		return m[to]
	}
	return false
}

// Exam 考试记录。
type Exam struct {
	ID        string            `json:"id"`
	PaperID   string            `json:"paper_id"`
	UserID    string            `json:"user_id"`
	StartTime time.Time         `json:"start_time"`
	EndTime   time.Time         `json:"end_time"`
	Status    string            `json:"status"`
	Answers   map[string]string `json:"answers"`
	Score     int               `json:"score"`
	CreatedAt time.Time         `json:"created_at"`
	UpdatedAt time.Time         `json:"updated_at"`
}

func (e *Exam) Validate() error {
	e.PaperID = strings.TrimSpace(e.PaperID)
	e.UserID = strings.TrimSpace(e.UserID)
	if e.PaperID == "" {
		return NewValidationError("paper_id", "试卷不能为空")
	}
	if e.UserID == "" {
		return NewValidationError("user_id", "考生不能为空")
	}
	if e.Status == "" {
		e.Status = ExamNotStarted
	}
	if e.Status != ExamNotStarted && e.Status != ExamInProgress && e.Status != ExamSubmitted && e.Status != ExamGraded {
		return NewValidationError("status", "考试状态不合法")
	}
	return nil
}

// ExamFilter 考试筛选条件。
type ExamFilter struct {
	PaperID string
	UserID  string
	Status  string
}

func (f ExamFilter) Match(e *Exam) bool {
	if f.PaperID != "" && e.PaperID != f.PaperID {
		return false
	}
	if f.UserID != "" && e.UserID != f.UserID {
		return false
	}
	if f.Status != "" && e.Status != f.Status {
		return false
	}
	return true
}
