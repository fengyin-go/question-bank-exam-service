package service

import (
	"sort"
	"time"

	"exam/internal/model"
	"exam/pkg/idgen"
)

func (s *Service) CreateQuestion(q model.Question) (*model.Question, error) {
	if err := q.Validate(); err != nil {
		return nil, err
	}
	if _, err := s.store.GetBank(q.BankID); err != nil {
		return nil, model.NewValidationError("bank_id", "题库不存在")
	}
	q.ID = idgen.Hex()
	q.CreatedAt = time.Now()
	q.UpdatedAt = q.CreatedAt
	if err := s.store.CreateQuestion(&q); err != nil {
		return nil, err
	}
	return &q, nil
}

func (s *Service) GetQuestion(id string) (*model.Question, error) {
	return s.store.GetQuestion(id)
}

func (s *Service) ListQuestions(filter model.QuestionFilter, page, size int) ([]*model.Question, int, error) {
	all := s.store.ListQuestions()
	matched := make([]*model.Question, 0, len(all))
	for _, q := range all {
		if filter.Match(q) {
			matched = append(matched, q)
		}
	}
	sort.Slice(matched, func(i, j int) bool {
		return matched[i].CreatedAt.After(matched[j].CreatedAt)
	})
	total := len(matched)
	start := (page - 1) * size
	if start >= total {
		return []*model.Question{}, total, nil
	}
	end := start + size
	if end > total {
		end = total
	}
	return matched[start:end], total, nil
}

func (s *Service) UpdateQuestion(id string, q model.Question) (*model.Question, error) {
	existing, err := s.store.GetQuestion(id)
	if err != nil {
		return nil, err
	}
	if q.BankID != "" {
		if _, err := s.store.GetBank(q.BankID); err != nil {
			return nil, model.NewValidationError("bank_id", "题库不存在")
		}
		existing.BankID = q.BankID
	}
	if q.Content != "" {
		existing.Content = q.Content
	}
	if q.Answer != "" {
		existing.Answer = q.Answer
	}
	if q.Type != "" {
		existing.Type = q.Type
	}
	if q.Difficulty != "" {
		existing.Difficulty = q.Difficulty
	}
	if q.Score > 0 {
		existing.Score = q.Score
	}
	if len(q.Options) > 0 {
		existing.Options = q.Options
	}
	if q.Status != "" {
		existing.Status = q.Status
	}
	if err := existing.Validate(); err != nil {
		return nil, err
	}
	existing.UpdatedAt = time.Now()
	if err := s.store.UpdateQuestion(existing); err != nil {
		return nil, err
	}
	return existing, nil
}

func (s *Service) DeleteQuestion(id string) error {
	return s.store.DeleteQuestion(id)
}

// BatchFailure 批量操作中单个条目的失败信息。
type BatchFailure struct {
	Index int    `json:"index"`
	Error string `json:"error"`
}

// BatchImportResult 批量导入题目结果。
type BatchImportResult struct {
	Success []*model.Question `json:"success"`
	Failed  []BatchFailure    `json:"failed"`
}

// BatchImportQuestions 批量导入题目（逐题独立校验，单题失败不影响其余）。
func (s *Service) BatchImportQuestions(questions []model.Question) (*BatchImportResult, error) {
	result := &BatchImportResult{Success: []*model.Question{}, Failed: []BatchFailure{}}
	if len(questions) == 0 {
		return nil, model.NewValidationError("questions", "导入列表不能为空")
	}
	for i, q := range questions {
		created, err := s.CreateQuestion(q)
		if err != nil {
			result.Failed = append(result.Failed, BatchFailure{Index: i, Error: err.Error()})
			continue
		}
		result.Success = append(result.Success, created)
	}
	return result, nil
}

// ListQuestionTypes 返回支持的题型列表。
func (s *Service) ListQuestionTypes() []string {
	return []string{
		model.QuestionTypeSingleChoice,
		model.QuestionTypeMultipleChoice,
		model.QuestionTypeTrueFalse,
		model.QuestionTypeFillBlank,
	}
}
