package service

import (
	"sort"
	"time"

	"exam/internal/model"
	"exam/pkg/idgen"
)

func (s *Service) CreateBank(b model.Bank) (*model.Bank, error) {
	if err := b.Validate(); err != nil {
		return nil, err
	}
	b.ID = idgen.Hex()
	b.CreatedAt = time.Now()
	b.UpdatedAt = b.CreatedAt
	if err := s.store.CreateBank(&b); err != nil {
		return nil, err
	}
	return &b, nil
}

func (s *Service) GetBank(id string) (*model.Bank, error) {
	return s.store.GetBank(id)
}

func (s *Service) ListBanks(filter model.BankFilter, page, size int) ([]*model.Bank, int, error) {
	all := s.store.ListBanks()
	matched := make([]*model.Bank, 0, len(all))
	for _, b := range all {
		if filter.Match(b) {
			matched = append(matched, b)
		}
	}
	sort.Slice(matched, func(i, j int) bool {
		return matched[i].CreatedAt.After(matched[j].CreatedAt)
	})
	total := len(matched)
	start := (page - 1) * size
	if start >= total {
		return []*model.Bank{}, total, nil
	}
	end := start + size
	if end > total {
		end = total
	}
	return matched[start:end], total, nil
}

func (s *Service) UpdateBank(id string, b model.Bank) (*model.Bank, error) {
	existing, err := s.store.GetBank(id)
	if err != nil {
		return nil, err
	}
	if b.Name != "" {
		existing.Name = b.Name
	}
	if b.Description != "" {
		existing.Description = b.Description
	}
	if b.Category != "" {
		existing.Category = b.Category
	}
	if b.Status != "" {
		existing.Status = b.Status
	}
	if err := existing.Validate(); err != nil {
		return nil, err
	}
	existing.UpdatedAt = time.Now()
	if err := s.store.UpdateBank(existing); err != nil {
		return nil, err
	}
	return existing, nil
}

func (s *Service) DeleteBank(id string) error {
	return s.store.DeleteBank(id)
}

// BankDetail 题库详情 + 题目统计。
type BankDetail struct {
	Bank            *model.Bank `json:"bank"`
	QuestionCount   int         `json:"question_count"`
	ActiveCount     int         `json:"active_count"`
	PaperCount      int         `json:"paper_count"`
	TypeBreakdown   map[string]int `json:"type_breakdown"`
	DifficultyCount map[string]int `json:"difficulty_count"`
}

// GetBankDetail 返回题库详情及其题目构成统计。
func (s *Service) GetBankDetail(id string) (*BankDetail, error) {
	b, err := s.store.GetBank(id)
	if err != nil {
		return nil, err
	}
	detail := &BankDetail{
		Bank:            b,
		QuestionCount:   s.store.CountQuestionsByBank(id),
		ActiveCount:     s.store.CountActiveQuestionsByBank(id),
		TypeBreakdown:   make(map[string]int),
		DifficultyCount: make(map[string]int),
	}
	for _, p := range s.store.ListPapers() {
		if p.BankID == id {
			detail.PaperCount++
		}
	}
	for _, q := range s.store.ListQuestionsByBank(id) {
		detail.TypeBreakdown[q.Type]++
		detail.DifficultyCount[q.Difficulty]++
	}
	return detail, nil
}
