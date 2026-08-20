package service

import (
	"sort"
	"time"

	"exam/internal/model"
	"exam/pkg/idgen"
)

func (s *Service) CreateExam(e model.Exam) (*model.Exam, error) {
	if err := e.Validate(); err != nil {
		return nil, err
	}
	if _, err := s.store.GetPaper(e.PaperID); err != nil {
		return nil, model.NewValidationError("paper_id", "试卷不存在")
	}
	if _, err := s.store.GetUser(e.UserID); err != nil {
		return nil, model.NewValidationError("user_id", "用户不存在")
	}
	if e.Answers == nil {
		e.Answers = make(map[string]string)
	}
	e.ID = idgen.Hex()
	e.Status = model.ExamNotStarted
	e.CreatedAt = time.Now()
	e.UpdatedAt = e.CreatedAt
	if err := s.store.CreateExam(&e); err != nil {
		return nil, err
	}
	return &e, nil
}

func (s *Service) GetExam(id string) (*model.Exam, error) {
	return s.store.GetExam(id)
}

// ExamView 考试展示视图，补充试卷名与成绩信息。
type ExamView struct {
	ID          string  `json:"id"`
	PaperID     string  `json:"paper_id"`
	PaperName   string  `json:"paper_name"`
	UserID      string  `json:"user_id"`
	StartTime   string  `json:"start_time"`
	EndTime     string  `json:"end_time"`
	Status      string  `json:"status"`
	Answers     int     `json:"answers"`
	TotalScore  int     `json:"total_score"`
	MaxScore    int     `json:"max_score"`
	Percentage  float64 `json:"percentage"`
	Passed      bool    `json:"passed"`
	CreatedAt   string  `json:"created_at"`
}

// GetExamView 获取考试详情视图。
func (s *Service) GetExamView(id string) (*ExamView, error) {
	e, err := s.store.GetExam(id)
	if err != nil {
		return nil, err
	}
	return s.buildExamView(e), nil
}

// ListExamViews 列出考试视图。
func (s *Service) ListExamViews(filter model.ExamFilter, page, size int) ([]*ExamView, int, error) {
	all := s.store.ListExams()
	matched := make([]*model.Exam, 0, len(all))
	for _, e := range all {
		if filter.Match(e) {
			matched = append(matched, e)
		}
	}
	sort.Slice(matched, func(i, j int) bool {
		return matched[i].CreatedAt.After(matched[j].CreatedAt)
	})
	total := len(matched)
	start := (page - 1) * size
	if start >= total {
		return []*ExamView{}, total, nil
	}
	end := start + size
	if end > total {
		end = total
	}
	views := make([]*ExamView, 0, end-start)
	for _, e := range matched[start:end] {
		views = append(views, s.buildExamView(e))
	}
	return views, total, nil
}

func (s *Service) buildExamView(e *model.Exam) *ExamView {
	view := &ExamView{
		ID: e.ID, PaperID: e.PaperID, UserID: e.UserID, Status: e.Status,
		TotalScore: e.Score,
		CreatedAt:  e.CreatedAt.Format(time.RFC3339),
		Answers:    len(e.Answers),
	}
	if !e.StartTime.IsZero() {
		view.StartTime = e.StartTime.Format(time.RFC3339)
	}
	if !e.EndTime.IsZero() {
		view.EndTime = e.EndTime.Format(time.RFC3339)
	}
	if p, err := s.store.GetPaper(e.PaperID); err == nil {
		view.PaperName = p.Name
		view.MaxScore = p.TotalScore
	}
	if sc, err := s.store.GetScoreByExam(e.ID); err == nil {
		view.Percentage = sc.Percentage
		view.Passed = sc.Passed
	}
	return view
}

func (s *Service) ListExams(filter model.ExamFilter, page, size int) ([]*model.Exam, int, error) {
	all := s.store.ListExams()
	matched := make([]*model.Exam, 0, len(all))
	for _, e := range all {
		if filter.Match(e) {
			matched = append(matched, e)
		}
	}
	sort.Slice(matched, func(i, j int) bool {
		return matched[i].CreatedAt.After(matched[j].CreatedAt)
	})
	total := len(matched)
	start := (page - 1) * size
	if start >= total {
		return []*model.Exam{}, total, nil
	}
	end := start + size
	if end > total {
		end = total
	}
	return matched[start:end], total, nil
}

func (s *Service) DeleteExam(id string) error {
	return s.store.DeleteExam(id)
}

// StartExam 开始考试：not_started -> in_progress。
func (s *Service) StartExam(id string) (*model.Exam, error) {
	e, err := s.store.GetExam(id)
	if err != nil {
		return nil, err
	}
	if !model.CanTransitionExam(e.Status, model.ExamInProgress) {
		return nil, model.NewValidationError("status", "当前状态不可开始考试")
	}
	e.Status = model.ExamInProgress
	e.StartTime = time.Now()
	e.UpdatedAt = e.StartTime
	if err := s.store.UpdateExam(e); err != nil {
		return nil, err
	}
	return e, nil
}

// SubmitExam 提交答卷：in_progress -> submitted。
func (s *Service) SubmitExam(id string, answers map[string]string) (*model.Exam, error) {
	e, err := s.store.GetExam(id)
	if err != nil {
		return nil, err
	}
	if !model.CanTransitionExam(e.Status, model.ExamSubmitted) {
		return nil, model.NewValidationError("status", "当前状态不可提交")
	}
	paper, err := s.store.GetPaper(e.PaperID)
	if err != nil {
		return nil, err
	}
	if e.Answers == nil {
		e.Answers = make(map[string]string)
	}
	for qid, ans := range answers {
		found := false
		for _, pid := range paper.QuestionIDs {
			if pid == qid {
				found = true
				break
			}
		}
		if !found {
			return nil, model.NewValidationError("answers", "包含不属于本试卷的题目")
		}
		e.Answers[qid] = ans
	}
	e.Status = model.ExamSubmitted
	e.EndTime = time.Now()
	e.UpdatedAt = e.EndTime
	if err := s.store.UpdateExam(e); err != nil {
		return nil, err
	}
	return e, nil
}

// GradeExam 自动判分：submitted -> graded，并生成成绩记录与单题答题记录。
func (s *Service) GradeExam(id string) (*model.Score, error) {
	e, err := s.store.GetExam(id)
	if err != nil {
		return nil, err
	}
	if !model.CanTransitionExam(e.Status, model.ExamGraded) {
		return nil, model.NewValidationError("status", "当前状态不可判分")
	}
	paper, err := s.store.GetPaper(e.PaperID)
	if err != nil {
		return nil, err
	}
	totalScore := 0
	judgement := make(map[string]int)
	maxByQ := make(map[string]int)
	for _, qid := range paper.QuestionIDs {
		q, err := s.store.GetQuestion(qid)
		if err != nil {
			continue
		}
		maxByQ[qid] = q.Score
		if ans, ok := e.Answers[qid]; ok {
			if isCorrect(q, ans) {
				totalScore += q.Score
				judgement[qid] = q.Score
			} else {
				judgement[qid] = 0
			}
		} else {
			judgement[qid] = 0
		}
	}
	e.Score = totalScore
	e.Status = model.ExamGraded
	e.UpdatedAt = time.Now()
	if err := s.store.UpdateExam(e); err != nil {
		return nil, err
	}
	maxScore := 0
	for _, qid := range paper.QuestionIDs {
		if q, err := s.store.GetQuestion(qid); err == nil {
			maxScore += q.Score
		}
	}
	if maxScore == 0 {
		maxScore = 1
	}
	pct := float64(totalScore) / float64(maxScore) * 100
	passScore := 60
	if s.cfg != nil && s.cfg.PassScore > 0 {
		passScore = s.cfg.PassScore
	}
	sc := &model.Score{
		ID:         idgen.Hex(),
		ExamID:     e.ID,
		UserID:     e.UserID,
		PaperID:    e.PaperID,
		TotalScore: totalScore,
		MaxScore:   maxScore,
		Percentage: round(pct, 2),
		Passed:     pct >= float64(passScore),
		GradedAt:   time.Now(),
		CreatedAt:  time.Now(),
	}
	if err := sc.Validate(); err != nil {
		return nil, err
	}
	if err := s.store.CreateScore(sc); err != nil {
		return nil, err
	}
	// 落库单题答题记录，支撑答题详情与题目正确率报表
	if err := s.SaveExamAnswers(ExamAnswerInput{
		ExamID: e.ID, UserID: e.UserID, PaperID: e.PaperID,
		Answers: e.Answers, Judgement: judgement, MaxByQ: maxByQ,
		TotalScore: totalScore, MaxScore: maxScore,
	}); err != nil {
		return nil, err
	}
	return sc, nil
}

// AverageScoreByUser 计算指定用户的平均得分（保留两位小数）。
func (s *Service) AverageScoreByUser(userID string) (float64, error) {
	if _, err := s.store.GetUser(userID); err != nil {
		return 0, model.NewValidationError("user_id", "用户不存在")
	}
	total := 0.0
	count := 0
	for _, sc := range s.store.ListScores() {
		if sc.UserID == userID {
			total += float64(sc.TotalScore)
			count++
		}
	}
	if count == 0 {
		return 0, nil
	}
	return round(total/float64(count), 2), nil
}

func isCorrect(q *model.Question, answer string) bool {
	if q.Type == model.QuestionTypeMultipleChoice {
		return normalizeAnswer(q.Answer) == normalizeAnswer(answer)
	}
	return q.Answer == answer
}

func normalizeAnswer(s string) string {
	var out []byte
	for i := 0; i < len(s); i++ {
		c := s[i]
		if (c >= 'a' && c <= 'z') || (c >= '0' && c <= '9') {
			out = append(out, c)
		} else if c >= 'A' && c <= 'Z' {
			out = append(out, c-'A'+'a')
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i] < out[j] })
	return string(out)
}

func round(v float64, places int) float64 {
	p := 1.0
	for i := 0; i < places; i++ {
		p *= 10
	}
	return float64(int(v*p+0.5)) / p
}
