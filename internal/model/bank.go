package model

import (
	"strings"
	"time"
)

const (
	BankActive   = "active"
	BankInactive = "inactive"
)

// Bank 题库。
type Bank struct {
	ID          string    `json:"id"`
	Name        string    `json:"name"`
	Description string    `json:"description"`
	Category    string    `json:"category"`
	Status      string    `json:"status"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

func (b *Bank) Validate() error {
	b.Name = strings.TrimSpace(b.Name)
	b.Description = strings.TrimSpace(b.Description)
	b.Category = strings.TrimSpace(b.Category)
	if b.Name == "" {
		return NewValidationError("name", "题库名称不能为空")
	}
	if b.Category == "" {
		return NewValidationError("category", "题库分类不能为空")
	}
	if b.Status == "" {
		b.Status = BankActive
	}
	if b.Status != BankActive && b.Status != BankInactive {
		return NewValidationError("status", "题库状态不合法")
	}
	return nil
}

// BankFilter 题库筛选条件。
type BankFilter struct {
	Category string
	Status   string
	Keyword  string
}

func (f BankFilter) Match(b *Bank) bool {
	if f.Category != "" && b.Category != f.Category {
		return false
	}
	if f.Status != "" && b.Status != f.Status {
		return false
	}
	if k := strings.ToLower(strings.TrimSpace(f.Keyword)); k != "" {
		if !strings.Contains(strings.ToLower(b.Name), k) &&
			!strings.Contains(strings.ToLower(b.Description), k) {
			return false
		}
	}
	return true
}
