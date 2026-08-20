package model

// ExamAnswer 单题答题记录（每次提交快照）。
type ExamAnswer struct {
	ID         string `json:"id"`
	ExamID     string `json:"exam_id"`
	QuestionID string `json:"question_id"`
	UserAnswer string `json:"user_answer"`
	Correct    bool   `json:"correct"`
	Score      int    `json:"score"`
	MaxScore   int    `json:"max_score"`
}

func (a *ExamAnswer) Validate() error {
	if a.ExamID == "" {
		return NewValidationError("exam_id", "考试记录不能为空")
	}
	if a.QuestionID == "" {
		return NewValidationError("question_id", "题目不能为空")
	}
	if a.MaxScore < 0 {
		return NewValidationError("max_score", "满分不能为负")
	}
	if a.Score < 0 || a.Score > a.MaxScore {
		return NewValidationError("score", "得分不合法")
	}
	return nil
}
