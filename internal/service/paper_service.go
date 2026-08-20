package service

import (
	"math/rand"
	"sort"
	"time"

	"exam/internal/model"
	"exam/pkg/idgen"
)

func (s *Service) CreatePaper(p model.Paper) (*model.Paper, error) {
	if err := p.Validate(); err != nil {
		return nil, err
	}
	if _, err := s.store.GetBank(p.BankID); err != nil {
		return nil, model.NewValidationError("bank_id", "题库不存在")
	}
	p.ID = idgen.Hex()
	p.CreatedAt = time.Now()
	p.UpdatedAt = p.CreatedAt
	if p.QuestionIDs == nil {
		p.QuestionIDs = []string{}
	}
	p.TotalScore = s.calcTotalScore(p.QuestionIDs)
	if err := s.store.CreatePaper(&p); err != nil {
		return nil, err
	}
	return &p, nil
}

func (s *Service) GetPaper(id string) (*model.Paper, error) {
	return s.store.GetPaper(id)
}

func (s *Service) ListPapers(filter model.PaperFilter, page, size int) ([]*model.Paper, int, error) {
	all := s.store.ListPapers()
	matched := make([]*model.Paper, 0, len(all))
	for _, p := range all {
		if filter.Match(p) {
			matched = append(matched, p)
		}
	}
	sort.Slice(matched, func(i, j int) bool {
		return matched[i].CreatedAt.After(matched[j].CreatedAt)
	})
	total := len(matched)
	start := (page - 1) * size
	if start >= total {
		return []*model.Paper{}, total, nil
	}
	end := start + size
	if end > total {
		end = total
	}
	return matched[start:end], total, nil
}

func (s *Service) UpdatePaper(id string, p model.Paper) (*model.Paper, error) {
	existing, err := s.store.GetPaper(id)
	if err != nil {
		return nil, err
	}
	if p.Name != "" {
		existing.Name = p.Name
	}
	if p.Description != "" {
		existing.Description = p.Description
	}
	if p.DurationMinutes > 0 {
		existing.DurationMinutes = p.DurationMinutes
	}
	if p.Status != "" {
		existing.Status = p.Status
	}
	if len(p.QuestionIDs) > 0 {
		existing.QuestionIDs = p.QuestionIDs
		existing.TotalScore = s.calcTotalScore(p.QuestionIDs)
	}
	if err := existing.Validate(); err != nil {
		return nil, err
	}
	existing.UpdatedAt = time.Now()
	if err := s.store.UpdatePaper(existing); err != nil {
		return nil, err
	}
	return existing, nil
}

func (s *Service) DeletePaper(id string) error {
	return s.store.DeletePaper(id)
}

// GeneratePaper 从题库随机抽题组卷。
func (s *Service) GeneratePaper(bankID, name string, description string, count int, duration int, difficulty string) (*model.Paper, error) {
	if _, err := s.store.GetBank(bankID); err != nil {
		return nil, model.NewValidationError("bank_id", "题库不存在")
	}
	if name == "" {
		return nil, model.NewValidationError("name", "试卷名称不能为空")
	}
	if count <= 0 {
		return nil, model.NewValidationError("count", "抽题数量必须大于 0")
	}
	if duration <= 0 {
		return nil, model.NewValidationError("duration", "考试时长必须大于 0")
	}
	all := s.store.ListQuestionsByBank(bankID)
	available := make([]*model.Question, 0, len(all))
	for _, q := range all {
		if q.Status != model.QuestionActive {
			continue
		}
		if difficulty != "" && q.Difficulty != difficulty {
			continue
		}
		available = append(available, q)
	}
	if len(available) < count {
		return nil, model.NewValidationError("count", "题库可用题目不足")
	}
	r := rand.New(rand.NewSource(time.Now().UnixNano()))
	r.Shuffle(len(available), func(i, j int) {
		available[i], available[j] = available[j], available[i]
	})
	questionIDs := make([]string, 0, count)
	for i := 0; i < count; i++ {
		questionIDs = append(questionIDs, available[i].ID)
	}
	p := model.Paper{
		BankID:          bankID,
		Name:            name,
		Description:     description,
		DurationMinutes: duration,
		QuestionIDs:     questionIDs,
		Status:          model.PaperPublished,
	}
	return s.CreatePaper(p)
}

// GeneratePaperBySelections 按题型/难度选单从题库随机抽题组卷，各选单数量需与题库匹配。
func (s *Service) GeneratePaperBySelections(bankID, name string, description string, duration int, selections []model.QuestionSelection) (*model.Paper, error) {
	if _, err := s.store.GetBank(bankID); err != nil {
		return nil, model.NewValidationError("bank_id", "题库不存在")
	}
	if name == "" {
		return nil, model.NewValidationError("name", "试卷名称不能为空")
	}
	if duration <= 0 {
		return nil, model.NewValidationError("duration", "考试时长必须大于 0")
	}
	if len(selections) == 0 {
		return nil, model.NewValidationError("selections", "至少配置一个抽题选单")
	}
	pool := s.store.ListQuestionsByBank(bankID)
	r := rand.New(rand.NewSource(time.Now().UnixNano()))
	questionIDs := make([]string, 0)
	for _, sel := range selections {
		if err := sel.Validate(); err != nil {
			return nil, err
		}
		available := make([]*model.Question, 0)
		for _, q := range pool {
			if q.Status != model.QuestionActive {
				continue
			}
			if sel.Type != "" && q.Type != sel.Type {
				continue
			}
			if sel.Difficulty != "" && q.Difficulty != sel.Difficulty {
				continue
			}
			available = append(available, q)
		}
		if len(available) < sel.Count {
			return nil, model.NewValidationError("selections", "所选题型/难度题目不足")
		}
		r.Shuffle(len(available), func(i, j int) {
			available[i], available[j] = available[j], available[i]
		})
		for i := 0; i < sel.Count; i++ {
			questionIDs = append(questionIDs, available[i].ID)
		}
	}
	p := model.Paper{
		BankID:          bankID,
		Name:            name,
		Description:     description,
		DurationMinutes: duration,
		QuestionIDs:     questionIDs,
		Status:          model.PaperPublished,
	}
	return s.CreatePaper(p)
}

// PublishPaper 发布试卷：draft -> published。
func (s *Service) PublishPaper(id string) (*model.Paper, error) {
	existing, err := s.store.GetPaper(id)
	if err != nil {
		return nil, err
	}
	if existing.Status != model.PaperDraft {
		return nil, model.NewValidationError("status", "仅草稿状态的试卷可以发布")
	}
	if len(existing.QuestionIDs) == 0 {
		return nil, model.NewValidationError("question_ids", "试卷必须包含题目")
	}
	existing.Status = model.PaperPublished
	existing.UpdatedAt = time.Now()
	if err := s.store.UpdatePaper(existing); err != nil {
		return nil, err
	}
	return existing, nil
}

// ArchivePaper 归档试卷：published -> archived。
func (s *Service) ArchivePaper(id string) (*model.Paper, error) {
	existing, err := s.store.GetPaper(id)
	if err != nil {
		return nil, err
	}
	if existing.Status != model.PaperPublished {
		return nil, model.NewValidationError("status", "仅已发布的试卷可以归档")
	}
	existing.Status = model.PaperArchived
	existing.UpdatedAt = time.Now()
	if err := s.store.UpdatePaper(existing); err != nil {
		return nil, err
	}
	return existing, nil
}

func (s *Service) calcTotalScore(questionIDs []string) int {
	total := 0
	for _, qid := range questionIDs {
		if q, err := s.store.GetQuestion(qid); err == nil {
			total += q.Score
		}
	}
	return total
}
