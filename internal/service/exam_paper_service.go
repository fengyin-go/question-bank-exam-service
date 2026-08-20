package service

import (
	"sort"
	"time"

	"exam/internal/model"
	"exam/pkg/idgen"
)

// SnapshotPaper 为试卷生成考试快照（固定题目与分值），保证组卷模板后续修改不影响历史考试。
func (s *Service) SnapshotPaper(paperID string) (*model.ExamPaper, error) {
	paper, err := s.store.GetPaper(paperID)
	if err != nil {
		return nil, err
	}
	if paper.Status != model.PaperPublished {
		return nil, model.NewValidationError("status", "仅已发布的试卷可以生成快照")
	}
	if _, err := s.store.GetBank(paper.BankID); err != nil {
		return nil, model.NewValidationError("bank_id", "题库不存在")
	}
	if existing, err := s.store.GetExamPaperByPaper(paperID); err == nil {
		return existing, nil
	}
	snapshot := &model.ExamPaper{
		ID:        idgen.Hex(),
		PaperID:   paper.ID,
		BankID:    paper.BankID,
		Name:      paper.Name,
		Questions: make([]*model.PaperQuestion, 0, len(paper.QuestionIDs)),
		Total:     paper.TotalScore,
		Duration:  paper.DurationMinutes,
		CreatedAt: time.Now().Format(time.RFC3339),
	}
	for _, qid := range paper.QuestionIDs {
		q, err := s.store.GetQuestion(qid)
		if err != nil {
			return nil, model.NewValidationError("question_ids", "试卷包含不存在的题目")
		}
		snapshot.Questions = append(snapshot.Questions, &model.PaperQuestion{
			QuestionID: q.ID,
			Score:      q.Score,
		})
	}
	if err := snapshot.Validate(); err != nil {
		return nil, err
	}
	if err := s.store.CreateExamPaper(snapshot); err != nil {
		return nil, err
	}
	return snapshot, nil
}

func (s *Service) GetExamPaper(id string) (*model.ExamPaper, error) {
	return s.store.GetExamPaper(id)
}

func (s *Service) GetExamPaperByPaper(paperID string) (*model.ExamPaper, error) {
	return s.store.GetExamPaperByPaper(paperID)
}

func (s *Service) ListExamPapers() ([]*model.ExamPaper, error) {
	all := s.store.ListExamPapers()
	sort.Slice(all, func(i, j int) bool {
		return all[i].CreatedAt > all[j].CreatedAt
	})
	return all, nil
}

// QuestionView 题目展示视图（答卷时不含答案，判分后返回详情）。
type QuestionView struct {
	ID         string   `json:"id"`
	BankID     string   `json:"bank_id"`
	Type       string   `json:"type"`
	Content    string   `json:"content"`
	Options    []string `json:"options"`
	Score      int      `json:"score"`
	Difficulty string   `json:"difficulty"`
}

// PaperDetail 试卷题目明细。
type PaperDetail struct {
	Paper  *model.Paper   `json:"paper"`
	Bank   *model.Bank    `json:"bank"`
	Items  []QuestionView `json:"items"`
	Total  int            `json:"total"`
	WithAnswer bool       `json:"with_answer"`
	Answers []string      `json:"answers,omitempty"`
}

// GetPaperDetail 返回试卷完整题目信息；withAnswer=true 时附带标准答案（判分场景用）。
func (s *Service) GetPaperDetail(paperID string, withAnswer bool) (*PaperDetail, error) {
	paper, err := s.store.GetPaper(paperID)
	if err != nil {
		return nil, err
	}
	bank, err := s.store.GetBank(paper.BankID)
	if err != nil {
		return nil, err
	}
	detail := &PaperDetail{
		Paper: paper, Bank: bank,
		Items: make([]QuestionView, 0, len(paper.QuestionIDs)),
		Total: paper.TotalScore, WithAnswer: withAnswer,
	}
	if withAnswer {
		detail.Answers = make([]string, 0, len(paper.QuestionIDs))
	}
	for _, qid := range paper.QuestionIDs {
		q, err := s.store.GetQuestion(qid)
		if err != nil {
			continue
		}
		detail.Items = append(detail.Items, QuestionView{
			ID: q.ID, BankID: q.BankID, Type: q.Type, Content: q.Content,
			Options: q.Options, Score: q.Score, Difficulty: q.Difficulty,
		})
		if withAnswer {
			detail.Answers = append(detail.Answers, q.Answer)
		}
	}
	return detail, nil
}
