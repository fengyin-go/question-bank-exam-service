package model

import (
	"strings"
	"time"
)

const (
	QuestionTypeSingleChoice   = "single_choice"
	QuestionTypeMultipleChoice = "multiple_choice"
	QuestionTypeTrueFalse      = "true_false"
	QuestionTypeFillBlank      = "fill_blank"

	DifficultyEasy   = "easy"
	DifficultyMedium = "medium"
	DifficultyHard   = "hard"

	QuestionActive   = "active"
	QuestionInactive = "inactive"
)

// Question 题目。
type Question struct {
	ID         string    `json:"id"`
	BankID     string    `json:"bank_id"`
	Type       string    `json:"type"`
	Content    string    `json:"content"`
	Options    []string  `json:"options"`
	Answer     string    `json:"answer"`
	Difficulty string    `json:"difficulty"`
	Score      int       `json:"score"`
	Status     string    `json:"status"`
	CreatedAt  time.Time `json:"created_at"`
	UpdatedAt  time.Time `json:"updated_at"`
}

func (q *Question) Validate() error {
	q.BankID = strings.TrimSpace(q.BankID)
	q.Type = strings.TrimSpace(q.Type)
	q.Content = strings.TrimSpace(q.Content)
	q.Answer = strings.TrimSpace(q.Answer)
	q.Difficulty = strings.TrimSpace(q.Difficulty)
	if q.BankID == "" {
		return NewValidationError("bank_id", "所属题库不能为空")
	}
	if q.Content == "" {
		return NewValidationError("content", "题目内容不能为空")
	}
	if q.Answer == "" {
		return NewValidationError("answer", "答案不能为空")
	}
	if q.Type == "" {
		q.Type = QuestionTypeSingleChoice
	}
	if !isValidQuestionType(q.Type) {
		return NewValidationError("type", "题型不合法")
	}
	if q.Difficulty == "" {
		q.Difficulty = DifficultyEasy
	}
	if !isValidDifficulty(q.Difficulty) {
		return NewValidationError("difficulty", "难度不合法")
	}
	if q.Score <= 0 {
		return NewValidationError("score", "分值必须大于 0")
	}
	if q.Type == QuestionTypeMultipleChoice || q.Type == QuestionTypeSingleChoice || q.Type == QuestionTypeTrueFalse {
		if len(q.Options) < 2 {
			return NewValidationError("options", "选择题至少提供 2 个选项")
		}
	}
	if q.Type == QuestionTypeTrueFalse {
		if q.Answer != "对" && q.Answer != "错" && q.Answer != "true" && q.Answer != "false" {
			return NewValidationError("answer", "判断题答案只能是对/错")
		}
	}
	if q.Type == QuestionTypeMultipleChoice {
		if !ContainsChar(q.Answer, 'A') && !ContainsChar(q.Answer, 'a') {
			return NewValidationError("answer", "多选题答案至少包含一个选项")
		}
		if maxIdx(q.Answer) >= len(q.Options) {
			return NewValidationError("answer", "答案选项超出题目选项范围")
		}
	}
	if q.Status == "" {
		q.Status = QuestionActive
	}
	if q.Status != QuestionActive && q.Status != QuestionInactive {
		return NewValidationError("status", "题目状态不合法")
	}
	return nil
}

func isValidQuestionType(t string) bool {
	switch t {
	case QuestionTypeSingleChoice, QuestionTypeMultipleChoice, QuestionTypeTrueFalse, QuestionTypeFillBlank:
		return true
	}
	return false
}

func isValidDifficulty(d string) bool {
	switch d {
	case DifficultyEasy, DifficultyMedium, DifficultyHard:
		return true
	}
	return false
}

// QuestionFilter 题目筛选条件。
type QuestionFilter struct {
	BankID     string
	Type       string
	Difficulty string
	Status     string
	Keyword    string
}

func (f QuestionFilter) Match(q *Question) bool {
	if f.BankID != "" && q.BankID != f.BankID {
		return false
	}
	if f.Type != "" && q.Type != f.Type {
		return false
	}
	if f.Difficulty != "" && q.Difficulty != f.Difficulty {
		return false
	}
	if f.Status != "" && q.Status != f.Status {
		return false
	}
	if k := strings.ToLower(strings.TrimSpace(f.Keyword)); k != "" {
		if !strings.Contains(strings.ToLower(q.Content), k) {
			return false
		}
	}
	return true
}

// ContainsChar 判断字符串中是否包含指定字符（忽略大小写）。
func ContainsChar(s string, c byte) bool {
	if c >= 'A' && c <= 'Z' {
		c = c - 'A' + 'a'
	}
	for i := 0; i < len(s); i++ {
		ch := s[i]
		if ch >= 'A' && ch <= 'Z' {
			ch = ch - 'A' + 'a'
		}
		if ch == c {
			return true
		}
	}
	return false
}

// maxIdx 返回答案字符串中出现的最大选项下标（A->0，B->1...），用于校验答案越界。
func maxIdx(answer string) int {
	idx := -1
	for i := 0; i < len(answer); i++ {
		c := answer[i]
		var n int
		switch {
		case c >= 'A' && c <= 'Z':
			n = int(c - 'A')
		case c >= 'a' && c <= 'z':
			n = int(c - 'a')
		default:
			continue
		}
		if n > idx {
			idx = n
		}
	}
	return idx
}
