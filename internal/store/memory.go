package store

import (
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
	scoreWrites     []string
	scoreTxAttempts int
	scoreWritten    map[string]bool
	scoreDelivered  map[string]bool
}

func NewMemoryStore() *MemoryStore {
	return &MemoryStore{
		users:          make(map[string]*model.User),
		banks:          make(map[string]*model.Bank),
		questions:      make(map[string]*model.Question),
		papers:         make(map[string]*model.Paper),
		exams:          make(map[string]*model.Exam),
		scores:         make(map[string]*model.Score),
		examPapers:     make(map[string]*model.ExamPaper),
		examAnswer:     make(map[string]*model.ExamAnswer),
		scoreWritten:   make(map[string]bool),
		scoreDelivered: make(map[string]bool),
	}
}

var _ Store = (*MemoryStore)(nil)
