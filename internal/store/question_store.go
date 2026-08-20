package store

import (
	"exam/internal/model"
)

func (s *MemoryStore) CreateQuestion(q *model.Question) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.questions[q.ID]; ok {
		return ErrConflict
	}
	s.questions[q.ID] = q
	return nil
}

func (s *MemoryStore) GetQuestion(id string) (*model.Question, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	q, ok := s.questions[id]
	if !ok {
		return nil, ErrNotFound
	}
	return q, nil
}

func (s *MemoryStore) ListQuestions() []*model.Question {
	s.mu.RLock()
	defer s.mu.RUnlock()
	list := make([]*model.Question, 0, len(s.questions))
	for _, q := range s.questions {
		list = append(list, q)
	}
	return list
}

func (s *MemoryStore) UpdateQuestion(q *model.Question) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.questions[q.ID]; !ok {
		return ErrNotFound
	}
	s.questions[q.ID] = q
	return nil
}

func (s *MemoryStore) DeleteQuestion(id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.questions[id]; !ok {
		return ErrNotFound
	}
	delete(s.questions, id)
	return nil
}

func (s *MemoryStore) ListQuestionsByBank(bankID string) []*model.Question {
	s.mu.RLock()
	defer s.mu.RUnlock()
	list := make([]*model.Question, 0)
	for _, q := range s.questions {
		if q.BankID == bankID {
			list = append(list, q)
		}
	}
	return list
}

func (s *MemoryStore) CountQuestionsByBank(bankID string) int {
	s.mu.RLock()
	defer s.mu.RUnlock()
	count := 0
	for _, q := range s.questions {
		if q.BankID == bankID {
			count++
		}
	}
	return count
}

func (s *MemoryStore) CountActiveQuestionsByBank(bankID string) int {
	s.mu.RLock()
	defer s.mu.RUnlock()
	count := 0
	for _, q := range s.questions {
		if q.BankID == bankID && q.Status == model.QuestionActive {
			count++
		}
	}
	return count
}
