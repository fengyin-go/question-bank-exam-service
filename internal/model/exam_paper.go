package model

// QuestionSelection 组卷选单：指定题型、难度与抽题数量。
type QuestionSelection struct {
	Type       string `json:"type"`
	Difficulty string `json:"difficulty"`
	Count      int    `json:"count"`
}

func (s QuestionSelection) Validate() error {
	if s.Type != "" && !isValidQuestionType(s.Type) {
		return NewValidationError("type", "题型不合法")
	}
	if s.Difficulty != "" && !isValidDifficulty(s.Difficulty) {
		return NewValidationError("difficulty", "难度不合法")
	}
	if s.Count <= 0 {
		return NewValidationError("count", "抽题数量必须大于 0")
	}
	return nil
}

// PaperQuestion 试卷题目快照。
type PaperQuestion struct {
	QuestionID string `json:"question_id"`
	Score      int    `json:"score"`
}

// ExamPaper 考试试卷（独立于组卷模板，题目以快照存储，避免题目修改影响历史考试）。
type ExamPaper struct {
	ID        string           `json:"id"`
	PaperID   string           `json:"paper_id"`
	BankID    string           `json:"bank_id"`
	Name      string           `json:"name"`
	Questions []*PaperQuestion `json:"questions"`
	Total     int              `json:"total"`
	Duration  int              `json:"duration"`
	CreatedAt string           `json:"created_at"`
}

func (p *ExamPaper) Validate() error {
	if p.PaperID == "" {
		return NewValidationError("paper_id", "源试卷不能为空")
	}
	if p.Name == "" {
		return NewValidationError("name", "试卷名称不能为空")
	}
	if len(p.Questions) == 0 {
		return NewValidationError("questions", "试卷题目不能为空")
	}
	if p.Total <= 0 {
		return NewValidationError("total", "试卷总分必须大于 0")
	}
	if p.Duration <= 0 {
		return NewValidationError("duration", "考试时长必须大于 0")
	}
	return nil
}
