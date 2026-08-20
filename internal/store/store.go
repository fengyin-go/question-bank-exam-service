// Package store 定义数据访问接口与内存实现。
package store

import (
	"context"
	"errors"

	"exam/internal/model"
)

var (
	ErrNotFound = errors.New("记录不存在")
	ErrConflict = errors.New("记录已存在或状态冲突")
)

// Store 聚合全部实体的数据访问方法，便于测试时替换实现。
type Store interface {
	// User
	CreateUser(u *model.User) error
	GetUser(id string) (*model.User, error)
	GetUserByUsername(username string) (*model.User, error)
	ListUsers() []*model.User
	UpdateUser(u *model.User) error
	DeleteUser(id string) error

	// Bank
	CreateBank(b *model.Bank) error
	GetBank(id string) (*model.Bank, error)
	ListBanks() []*model.Bank
	UpdateBank(b *model.Bank) error
	DeleteBank(id string) error

	// Question
	CreateQuestion(q *model.Question) error
	GetQuestion(id string) (*model.Question, error)
	ListQuestions() []*model.Question
	UpdateQuestion(q *model.Question) error
	DeleteQuestion(id string) error
	ListQuestionsByBank(bankID string) []*model.Question
	CountQuestionsByBank(bankID string) int
	CountActiveQuestionsByBank(bankID string) int

	// Paper
	CreatePaper(p *model.Paper) error
	GetPaper(id string) (*model.Paper, error)
	ListPapers() []*model.Paper
	UpdatePaper(p *model.Paper) error
	DeletePaper(id string) error

	// Exam
	CreateExam(e *model.Exam) error
	GetExam(id string) (*model.Exam, error)
	ListExams() []*model.Exam
	UpdateExam(e *model.Exam) error
	DeleteExam(id string) error
	ListExamsByUser(userID string) []*model.Exam
	ListExamsByPaper(paperID string) []*model.Exam

	// Score
	CreateScore(s *model.Score) error
	GetScore(id string) (*model.Score, error)
	GetScoreByExam(examID string) (*model.Score, error)
	ListScores() []*model.Score
	UpdateScore(s *model.Score) error
	DeleteScore(id string) error

	// ExamPaper（试卷快照）
	CreateExamPaper(p *model.ExamPaper) error
	GetExamPaper(id string) (*model.ExamPaper, error)
	GetExamPaperByPaper(paperID string) (*model.ExamPaper, error)
	ListExamPapers() []*model.ExamPaper
	DeleteExamPaper(id string) error

	// ExamAnswer（单题答题记录）
	CreateExamAnswer(a *model.ExamAnswer) error
	GetExamAnswer(id string) (*model.ExamAnswer, error)
	ListExamAnswers() []*model.ExamAnswer
	DeleteExamAnswer(id string) error
	ListExamAnswersByExam(examID string) []*model.ExamAnswer
	CountCorrectAnswersByExam(examID string) int
	RememberGradingContext(examID string, ctx context.Context)
	GradingContext(examID string, fallback context.Context) context.Context
	// ForgetGradingContext 清除某考试登记的判分 context，仅在 ctx 仍是当前登记项时清除，
	// 避免并发判分时互相误删对方的 context。
	ForgetGradingContext(examID string, ctx context.Context)
}
