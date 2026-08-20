package service

import (
	"sort"

	"exam/internal/model"
	"exam/pkg/idgen"
)

// AnswerDetail 单题判定结果。
type AnswerDetail struct {
	QuestionID string `json:"question_id"`
	Content    string `json:"content"`
	Type       string `json:"type"`
	UserAnswer string `json:"user_answer"`
	Correct    string `json:"correct"`
	Score      int    `json:"score"`
	MaxScore   int    `json:"max_score"`
}

// ExamAnswerView 答题记录视图（按题目顺序排列，含判定结果）。
type ExamAnswerView struct {
	ExamID  string          `json:"exam_id"`
	Score   int             `json:"score"`
	Max     int             `json:"max"`
	Percent float64         `json:"percent"`
	Details []*AnswerDetail `json:"details"`
}

// GetExamAnswers 返回一次考试的全部答题记录。
func (s *Service) GetExamAnswers(examID string) (*ExamAnswerView, error) {
	e, err := s.store.GetExam(examID)
	if err != nil {
		return nil, err
	}
	paper, err := s.store.GetPaper(e.PaperID)
	if err != nil {
		return nil, err
	}
	// 优先使用快照的题目与分值，快照缺失时回退到试卷
	max := paper.TotalScore
	view := &ExamAnswerView{
		ExamID: examID, Score: e.Score, Max: max,
		Details: make([]*AnswerDetail, 0, len(paper.QuestionIDs)),
	}
	if max > 0 {
		view.Percent = round(float64(e.Score)/float64(max)*100, 2)
	}
	for _, qid := range paper.QuestionIDs {
		q, err := s.store.GetQuestion(qid)
		if err != nil {
			continue
		}
		score := q.Score
		if examPaper, err := s.store.GetExamPaperByPaper(e.PaperID); err == nil {
			for _, pq := range examPaper.Questions {
				if pq.QuestionID == qid {
					score = pq.Score
					break
				}
			}
		}
		ad := &AnswerDetail{
			QuestionID: q.ID, Content: q.Content, Type: q.Type,
			MaxScore: score,
		}
		view.Details = append(view.Details, ad)
		for _, a := range s.store.ListExamAnswersByExam(examID) {
			if a.QuestionID == q.ID {
				ad.UserAnswer = a.UserAnswer
				ad.Correct = boolToChinese(a.Correct)
				ad.Score = a.Score
				break
			}
		}
		if ad.UserAnswer == "" {
			ad.Correct = "未作答"
		}
	}
	return view, nil
}

func boolToChinese(b bool) string {
	if b {
		return "正确"
	}
	return "错误"
}

// QuestionStat 单题正确率统计。
type QuestionStat struct {
	QuestionID string  `json:"question_id"`
	Content    string  `json:"content"`
	Type       string  `json:"type"`
	Difficulty string  `json:"difficulty"`
	Total      int     `json:"total"`
	Correct    int     `json:"correct"`
	Rate       float64 `json:"rate"`
}

// QuestionStatReport 按试卷聚合的题目正确率报表（从答题记录实时计算）。
type QuestionStatReport struct {
	PaperID string          `json:"paper_id"`
	Items   []*QuestionStat `json:"items"`
}

// GetQuestionStats 统计某试卷每道题的正确率，按正确率升序（薄弱题在前）。
func (s *Service) GetQuestionStats(paperID string) (*QuestionStatReport, error) {
	paper, err := s.store.GetPaper(paperID)
	if err != nil {
		return nil, err
	}
	report := &QuestionStatReport{PaperID: paperID, Items: make([]*QuestionStat, 0, len(paper.QuestionIDs))}
	for _, qid := range paper.QuestionIDs {
		q, err := s.store.GetQuestion(qid)
		if err != nil {
			continue
		}
		total, correct := 0, 0
		for _, e := range s.store.ListExamsByPaper(paperID) {
			if e.Status != model.ExamGraded {
				continue
			}
			for _, a := range s.store.ListExamAnswersByExam(e.ID) {
				if a.QuestionID == qid {
					total++
					if a.Correct {
						correct++
					}
					break
				}
			}
		}
		stat := &QuestionStat{
			QuestionID: q.ID, Content: truncate(q.Content, 40), Type: q.Type, Difficulty: q.Difficulty,
			Total: total, Correct: correct,
		}
		if total > 0 {
			stat.Rate = round(float64(correct)/float64(total)*100, 2)
		}
		report.Items = append(report.Items, stat)
	}
	sort.SliceStable(report.Items, func(i, j int) bool {
		return report.Items[i].Rate < report.Items[j].Rate
	})
	return report, nil
}

// ExamAnswerInput 批量保存答题记录。
type ExamAnswerInput struct {
	ExamID     string
	UserID     string
	PaperID    string
	Answers    map[string]string
	Judgement  map[string]int // questionID -> 得分
	MaxByQ     map[string]int // questionID -> 满分
	TotalScore int
	MaxScore   int
}

// SaveExamAnswers 在判分时落库单题答题记录，供答题详情与正确率报表使用。
func (s *Service) SaveExamAnswers(in ExamAnswerInput) error {
	for _, qid := range sortedKeys(in.Answers) {
		score := in.Judgement[qid]
		maxScore := in.MaxByQ[qid]
		if maxScore == 0 {
			maxScore = score
		}
		correct := score > 0
		a := &model.ExamAnswer{
			ID:         idgen.Hex(),
			ExamID:     in.ExamID,
			QuestionID: qid,
			UserAnswer: in.Answers[qid],
			Correct:    correct,
			Score:      score,
			MaxScore:   maxScore,
		}
		if err := a.Validate(); err != nil {
			return err
		}
		if err := s.store.CreateExamAnswer(a); err != nil {
			return err
		}
	}
	return nil
}

func sortedKeys(m map[string]string) []string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	return keys
}

func truncate(s string, n int) string {
	runes := []rune(s)
	if len(runes) <= n {
		return s
	}
	return string(runes[:n]) + "…"
}
