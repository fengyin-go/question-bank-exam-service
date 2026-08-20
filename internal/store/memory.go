package store

import (
	"context"
	"sync"

	"exam/internal/model"
)

type MemoryStore struct {
	mu              sync.RWMutex
	users           map[string]*model.User
	banks           map[string]*model.Bank
	questions       map[string]*model.Question
	papers          map[string]*model.Paper
	exams           map[string]*model.Exam
	scores          map[string]*model.Score
	examPapers      map[string]*model.ExamPaper
	examAnswer      map[string]*model.ExamAnswer
	gradingContexts map[string]context.Context
}

func NewMemoryStore() *MemoryStore {
	return &MemoryStore{
		users:           make(map[string]*model.User),
		banks:           make(map[string]*model.Bank),
		questions:       make(map[string]*model.Question),
		papers:          make(map[string]*model.Paper),
		exams:           make(map[string]*model.Exam),
		scores:          make(map[string]*model.Score),
		examPapers:      make(map[string]*model.ExamPaper),
		examAnswer:      make(map[string]*model.ExamAnswer),
		gradingContexts: make(map[string]context.Context),
	}
}

var _ Store = (*MemoryStore)(nil)
