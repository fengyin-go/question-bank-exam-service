package model

import (
	"strings"
	"time"
)

const (
	PaperDraft    = "draft"
	PaperPublished = "published"
	PaperArchived  = "archived"
)

// Paper 试卷。
type Paper struct {
	ID              string    `json:"id"`
	BankID          string    `json:"bank_id"`
	Name            string    `json:"name"`
	Description     string    `json:"description"`
	TotalScore      int       `json:"total_score"`
	DurationMinutes int       `json:"duration_minutes"`
	QuestionIDs     []string  `json:"question_ids"`
	Status          string    `json:"status"`
	CreatedAt       time.Time `json:"created_at"`
	UpdatedAt       time.Time `json:"updated_at"`
}

func (p *Paper) Validate() error {
	p.Name = strings.TrimSpace(p.Name)
	p.BankID = strings.TrimSpace(p.BankID)
	if p.Name == "" {
		return NewValidationError("name", "试卷名称不能为空")
	}
	if p.BankID == "" {
		return NewValidationError("bank_id", "所属题库不能为空")
	}
	if p.DurationMinutes <= 0 {
		return NewValidationError("duration_minutes", "考试时长必须大于 0")
	}
	if p.Status == "" {
		p.Status = PaperDraft
	}
	if p.Status != PaperDraft && p.Status != PaperPublished && p.Status != PaperArchived {
		return NewValidationError("status", "试卷状态不合法")
	}
	return nil
}

// PaperFilter 试卷筛选条件。
type PaperFilter struct {
	BankID  string
	Status  string
	Keyword string
}

func (f PaperFilter) Match(p *Paper) bool {
	if f.BankID != "" && p.BankID != f.BankID {
		return false
	}
	if f.Status != "" && p.Status != f.Status {
		return false
	}
	if k := strings.ToLower(strings.TrimSpace(f.Keyword)); k != "" {
		if !strings.Contains(strings.ToLower(p.Name), k) &&
			!strings.Contains(strings.ToLower(p.Description), k) {
			return false
		}
	}
	return true
}
