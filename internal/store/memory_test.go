package store

import (
	"testing"
	"time"

	"exam/internal/model"
)

func TestUserCRUDAndUnique(t *testing.T) {
	s := NewMemoryStore()
	u := &model.User{ID: "u1", Username: "alice", Role: model.RoleUser}
	if err := s.CreateUser(u); err != nil {
		t.Fatalf("create: %v", err)
	}
	if err := s.CreateUser(&model.User{ID: "u2", Username: "alice"}); err != ErrConflict {
		t.Fatalf("want conflict, got %v", err)
	}
	got, err := s.GetUserByUsername("alice")
	if err != nil || got.ID != "u1" {
		t.Fatalf("get by username: %v %v", got, err)
	}
	if _, err := s.GetUserByUsername("bob"); err != ErrNotFound {
		t.Fatalf("want not found, got %v", err)
	}
	if err := s.DeleteUser("u1"); err != nil {
		t.Fatalf("delete: %v", err)
	}
	if len(s.ListUsers()) != 0 {
		t.Fatal("want 0 users")
	}
}

func TestBankCRUD(t *testing.T) {
	s := NewMemoryStore()
	b := &model.Bank{ID: "b1", Name: "数学", Category: "理科"}
	if err := s.CreateBank(b); err != nil {
		t.Fatalf("create: %v", err)
	}
	got, err := s.GetBank("b1")
	if err != nil || got.Name != "数学" {
		t.Fatalf("get: %v %v", got, err)
	}
	b.Name = "高等数学"
	if err := s.UpdateBank(b); err != nil {
		t.Fatalf("update: %v", err)
	}
	if err := s.DeleteBank("b1"); err != nil {
		t.Fatalf("delete: %v", err)
	}
	if _, err := s.GetBank("b1"); err != ErrNotFound {
		t.Fatalf("want not found, got %v", err)
	}
}

func TestQuestionCRUDAndBankFilter(t *testing.T) {
	s := NewMemoryStore()
	q := &model.Question{ID: "q1", BankID: "b1", Content: "1+1=?", Answer: "2", Type: model.QuestionTypeSingleChoice, Difficulty: model.DifficultyEasy, Score: 5}
	if err := s.CreateQuestion(q); err != nil {
		t.Fatalf("create: %v", err)
	}
	if err := s.CreateQuestion(&model.Question{ID: "q1"}); err != ErrConflict {
		t.Fatalf("want conflict, got %v", err)
	}
	if len(s.ListQuestionsByBank("b1")) != 1 {
		t.Fatal("want 1 question in bank b1")
	}
	if len(s.ListQuestionsByBank("b2")) != 0 {
		t.Fatal("want 0 question in bank b2")
	}
	q.Content = "2+2=?"
	if err := s.UpdateQuestion(q); err != nil {
		t.Fatalf("update: %v", err)
	}
	if err := s.DeleteQuestion("q1"); err != nil {
		t.Fatalf("delete: %v", err)
	}
}

func TestPaperCRUD(t *testing.T) {
	s := NewMemoryStore()
	p := &model.Paper{ID: "p1", BankID: "b1", Name: "期末", DurationMinutes: 60, QuestionIDs: []string{"q1"}}
	if err := s.CreatePaper(p); err != nil {
		t.Fatalf("create: %v", err)
	}
	got, err := s.GetPaper("p1")
	if err != nil || got.Name != "期末" {
		t.Fatalf("get: %v %v", got, err)
	}
	p.Name = "期中"
	if err := s.UpdatePaper(p); err != nil {
		t.Fatalf("update: %v", err)
	}
	if err := s.DeletePaper("p1"); err != nil {
		t.Fatalf("delete: %v", err)
	}
}

func TestExamCRUDAndListBy(t *testing.T) {
	s := NewMemoryStore()
	e := &model.Exam{ID: "e1", PaperID: "p1", UserID: "u1", Status: model.ExamNotStarted}
	if err := s.CreateExam(e); err != nil {
		t.Fatalf("create: %v", err)
	}
	if len(s.ListExamsByUser("u1")) != 1 {
		t.Fatal("want 1 exam by user")
	}
	if len(s.ListExamsByPaper("p1")) != 1 {
		t.Fatal("want 1 exam by paper")
	}
	e.Status = model.ExamInProgress
	if err := s.UpdateExam(e); err != nil {
		t.Fatalf("update: %v", err)
	}
	if err := s.DeleteExam("e1"); err != nil {
		t.Fatalf("delete: %v", err)
	}
}

func TestScoreCRUDAndExamLookup(t *testing.T) {
	s := NewMemoryStore()
	sc := &model.Score{ID: "s1", ExamID: "e1", UserID: "u1", PaperID: "p1", TotalScore: 80, MaxScore: 100, Passed: true, GradedAt: time.Now()}
	if err := s.CreateScore(sc); err != nil {
		t.Fatalf("create: %v", err)
	}
	got, err := s.GetScoreByExam("e1")
	if err != nil || got.ID != "s1" {
		t.Fatalf("get by exam: %v %v", got, err)
	}
	if _, err := s.GetScoreByExam("e2"); err != ErrNotFound {
		t.Fatalf("want not found, got %v", err)
	}
	sc.TotalScore = 90
	if err := s.UpdateScore(sc); err != nil {
		t.Fatalf("update: %v", err)
	}
	if err := s.DeleteScore("s1"); err != nil {
		t.Fatalf("delete: %v", err)
	}
}

func TestUpdateNotFound(t *testing.T) {
	s := NewMemoryStore()
	if err := s.UpdateUser(&model.User{ID: "nope", Username: "x"}); err != ErrNotFound {
		t.Fatalf("user: want not found, got %v", err)
	}
	if err := s.UpdateBank(&model.Bank{ID: "nope", Name: "x"}); err != ErrNotFound {
		t.Fatalf("bank: want not found, got %v", err)
	}
	if err := s.UpdateQuestion(&model.Question{ID: "nope", Content: "x"}); err != ErrNotFound {
		t.Fatalf("question: want not found, got %v", err)
	}
	if err := s.UpdatePaper(&model.Paper{ID: "nope", Name: "x"}); err != ErrNotFound {
		t.Fatalf("paper: want not found, got %v", err)
	}
	if err := s.UpdateExam(&model.Exam{ID: "nope"}); err != ErrNotFound {
		t.Fatalf("exam: want not found, got %v", err)
	}
	if err := s.UpdateScore(&model.Score{ID: "nope", ExamID: "e1", UserID: "u1", PaperID: "p1"}); err != ErrNotFound {
		t.Fatalf("score: want not found, got %v", err)
	}
}

func TestDeleteNotFound(t *testing.T) {
	s := NewMemoryStore()
	if err := s.DeleteUser("nope"); err != ErrNotFound {
		t.Fatalf("user: %v", err)
	}
	if err := s.DeleteBank("nope"); err != ErrNotFound {
		t.Fatalf("bank: %v", err)
	}
	if err := s.DeleteQuestion("nope"); err != ErrNotFound {
		t.Fatalf("question: %v", err)
	}
	if err := s.DeletePaper("nope"); err != ErrNotFound {
		t.Fatalf("paper: %v", err)
	}
	if err := s.DeleteExam("nope"); err != ErrNotFound {
		t.Fatalf("exam: %v", err)
	}
	if err := s.DeleteScore("nope"); err != ErrNotFound {
		t.Fatalf("score: %v", err)
	}
}

func TestExamPaperCRUDAndByPaper(t *testing.T) {
	s := NewMemoryStore()
	p := &model.ExamPaper{ID: "ep1", PaperID: "p1", BankID: "b1", Name: "快照", Total: 10, Duration: 30,
		Questions: []*model.PaperQuestion{{QuestionID: "q1", Score: 10}}}
	if err := s.CreateExamPaper(p); err != nil {
		t.Fatalf("create: %v", err)
	}
	// 同源试卷唯一
	if err := s.CreateExamPaper(&model.ExamPaper{ID: "ep2", PaperID: "p1", Name: "x", Total: 1, Duration: 1}); err != ErrConflict {
		t.Fatalf("want conflict, got %v", err)
	}
	got, err := s.GetExamPaperByPaper("p1")
	if err != nil || got.ID != "ep1" {
		t.Fatalf("get by paper: %v %v", got, err)
	}
	if _, err := s.GetExamPaperByPaper("p2"); err != ErrNotFound {
		t.Fatalf("want not found, got %v", err)
	}
	if len(s.ListExamPapers()) != 1 {
		t.Fatal("want 1 exam paper")
	}
	if err := s.DeleteExamPaper("ep1"); err != nil {
		t.Fatalf("delete: %v", err)
	}
}

func TestExamAnswerCRUDAndCount(t *testing.T) {
	s := NewMemoryStore()
	a := &model.ExamAnswer{ID: "a1", ExamID: "e1", QuestionID: "q1", UserAnswer: "A", Correct: true, Score: 5, MaxScore: 5}
	if err := s.CreateExamAnswer(a); err != nil {
		t.Fatalf("create: %v", err)
	}
	if err := s.CreateExamAnswer(&model.ExamAnswer{ID: "a1"}); err != ErrConflict {
		t.Fatalf("want conflict, got %v", err)
	}
	wrong := &model.ExamAnswer{ID: "a2", ExamID: "e1", QuestionID: "q2", UserAnswer: "B", Correct: false, Score: 0, MaxScore: 5}
	if err := s.CreateExamAnswer(wrong); err != nil {
		t.Fatalf("create wrong: %v", err)
	}
	if len(s.ListExamAnswersByExam("e1")) != 2 {
		t.Fatal("want 2 answers for e1")
	}
	if s.CountCorrectAnswersByExam("e1") != 1 {
		t.Fatalf("want 1 correct, got %d", s.CountCorrectAnswersByExam("e1"))
	}
	if err := s.DeleteExamAnswer("a1"); err != nil {
		t.Fatalf("delete: %v", err)
	}
	if _, err := s.GetExamAnswer("a1"); err != ErrNotFound {
		t.Fatalf("want not found, got %v", err)
	}
}

func TestCountQuestionsByBank(t *testing.T) {
	s := NewMemoryStore()
	mustCreateQuestion := func(id, bankID, status string) {
		q := &model.Question{ID: id, BankID: bankID, Content: id, Answer: "A", Type: model.QuestionTypeSingleChoice,
			Options: []string{"A", "B"}, Difficulty: model.DifficultyEasy, Score: 5, Status: status}
		if err := s.CreateQuestion(q); err != nil {
			t.Fatalf("create %s: %v", id, err)
		}
	}
	mustCreateQuestion("q1", "b1", model.QuestionActive)
	mustCreateQuestion("q2", "b1", model.QuestionInactive)
	mustCreateQuestion("q3", "b1", model.QuestionActive)
	mustCreateQuestion("q4", "b2", model.QuestionActive)
	if s.CountQuestionsByBank("b1") != 3 {
		t.Fatalf("b1 total: want 3, got %d", s.CountQuestionsByBank("b1"))
	}
	if s.CountActiveQuestionsByBank("b1") != 2 {
		t.Fatalf("b1 active: want 2, got %d", s.CountActiveQuestionsByBank("b1"))
	}
	if s.CountActiveQuestionsByBank("b2") != 1 {
		t.Fatalf("b2 active: want 1, got %d", s.CountActiveQuestionsByBank("b2"))
	}
	if s.CountQuestionsByBank("b3") != 0 {
		t.Fatal("want 0 for empty bank")
	}
}
