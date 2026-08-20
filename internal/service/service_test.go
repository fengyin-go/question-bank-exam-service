package service

import (
	"testing"

	"exam/internal/config"
	"exam/internal/model"
	"exam/internal/store"
	"exam/pkg/logger"
)

func newTestService() *Service {
	cfg := &config.Config{MaxPageSize: 100, PassScore: 60}
	log := logger.NewLevel(logger.LevelError)
	return New(store.NewMemoryStore(), log, cfg)
}

func seedUser(s *Service, username string) *model.User {
	u, _ := s.CreateUser(model.User{Username: username}, "secret123")
	return u
}

func seedBank(s *Service, name string) *model.Bank {
	b, _ := s.CreateBank(model.Bank{Name: name, Category: "测试"})
	return b
}

func seedQuestion(s *Service, bankID, content, answer string, score int) *model.Question {
	q, _ := s.CreateQuestion(model.Question{
		BankID: bankID, Type: model.QuestionTypeSingleChoice,
		Content: content, Options: []string{"A", "B", "C", "D"},
		Answer: answer, Difficulty: model.DifficultyEasy, Score: score,
	})
	return q
}

func seedPaper(s *Service, bankID string, qids []string) *model.Paper {
	p, _ := s.CreatePaper(model.Paper{BankID: bankID, Name: "测试卷", DurationMinutes: 30, QuestionIDs: qids})
	return p
}

func TestCreateUserAndAuthenticate(t *testing.T) {
	s := newTestService()
	u := seedUser(s, "alice")
	if u.Role != model.RoleUser {
		t.Fatalf("want default role user, got %s", u.Role)
	}
	if _, err := s.CreateUser(model.User{Username: "alice"}, "x"); err == nil {
		t.Fatal("want duplicate username error")
	}
	got, err := s.Authenticate("alice", "secret123")
	if err != nil || got.ID != u.ID {
		t.Fatalf("auth: %v %v", got, err)
	}
	if _, err := s.Authenticate("alice", "wrong"); err == nil {
		t.Fatal("want wrong password error")
	}
	if _, err := s.Authenticate("nobody", "x"); err == nil {
		t.Fatal("want unknown user error")
	}
}

func TestHashPassword(t *testing.T) {
	if HashPassword("abc") == HashPassword("abd") {
		t.Fatal("different passwords should hash differently")
	}
	if HashPassword("abc") != HashPassword("abc") {
		t.Fatal("same password should hash consistently")
	}
}

func TestCreateUserRequiresPassword(t *testing.T) {
	s := newTestService()
	if _, err := s.CreateUser(model.User{Username: "bob"}, ""); err == nil {
		t.Fatal("want password required error")
	}
}

func TestBankCRUD(t *testing.T) {
	s := newTestService()
	b, err := s.CreateBank(model.Bank{Name: "数学", Category: "理科"})
	if err != nil {
		t.Fatalf("create: %v", err)
	}
	if _, err := s.GetBank(b.ID); err != nil {
		t.Fatalf("get: %v", err)
	}
	updated, err := s.UpdateBank(b.ID, model.Bank{Name: "高等数学"})
	if err != nil || updated.Name != "高等数学" {
		t.Fatalf("update: %v %v", updated, err)
	}
	if err := s.DeleteBank(b.ID); err != nil {
		t.Fatalf("delete: %v", err)
	}
}

func TestQuestionRequiresBank(t *testing.T) {
	s := newTestService()
	if _, err := s.CreateQuestion(model.Question{BankID: "nope", Content: "x", Answer: "y", Score: 5}); err == nil {
		t.Fatal("want missing bank error")
	}
}

func TestQuestionFilter(t *testing.T) {
	s := newTestService()
	b := seedBank(s, "题库")
	seedQuestion(s, b.ID, "1+1=?", "2", 5)
	seedQuestion(s, b.ID, "2+2=?", "4", 10)
	items, total, err := s.ListQuestions(model.QuestionFilter{Keyword: "1+1"}, 1, 10)
	if err != nil || total != 1 {
		t.Fatalf("filter: total=%d err=%v", total, err)
	}
	if items[0].Content != "1+1=?" {
		t.Fatalf("want 1+1=?, got %s", items[0].Content)
	}
}

func TestPaperCRUD(t *testing.T) {
	s := newTestService()
	b := seedBank(s, "题库")
	q1 := seedQuestion(s, b.ID, "1+1=?", "2", 5)
	q2 := seedQuestion(s, b.ID, "2+2=?", "4", 10)
	p, err := s.CreatePaper(model.Paper{BankID: b.ID, Name: "期末", DurationMinutes: 60, QuestionIDs: []string{q1.ID, q2.ID}})
	if err != nil {
		t.Fatalf("create: %v", err)
	}
	if p.TotalScore != 15 {
		t.Fatalf("want total score 15, got %d", p.TotalScore)
	}
	if _, err := s.GetPaper(p.ID); err != nil {
		t.Fatalf("get: %v", err)
	}
	updated, err := s.UpdatePaper(p.ID, model.Paper{Name: "期中"})
	if err != nil || updated.Name != "期中" {
		t.Fatalf("update: %v %v", updated, err)
	}
}

func TestGeneratePaper(t *testing.T) {
	s := newTestService()
	b := seedBank(s, "题库")
	for i := 0; i < 5; i++ {
		seedQuestion(s, b.ID, "题目", "A", 5)
	}
	p, err := s.GeneratePaper(b.ID, "随机卷", "", 3, 30, "")
	if err != nil {
		t.Fatalf("generate: %v", err)
	}
	if len(p.QuestionIDs) != 3 {
		t.Fatalf("want 3 questions, got %d", len(p.QuestionIDs))
	}
	if p.TotalScore != 15 {
		t.Fatalf("want total score 15, got %d", p.TotalScore)
	}
	_, err = s.GeneratePaper(b.ID, "超量卷", "", 10, 30, "")
	if err == nil {
		t.Fatal("want insufficient questions error")
	}
}

func TestExamLifecycleAndGrade(t *testing.T) {
	s := newTestService()
	u := seedUser(s, "alice")
	b := seedBank(s, "题库")
	q1 := seedQuestion(s, b.ID, "1+1=?", "2", 5)
	q2 := seedQuestion(s, b.ID, "2+2=?", "4", 10)
	p := seedPaper(s, b.ID, []string{q1.ID, q2.ID})
	exam, err := s.CreateExam(model.Exam{PaperID: p.ID, UserID: u.ID})
	if err != nil {
		t.Fatalf("create exam: %v", err)
	}
	if exam.Status != model.ExamNotStarted {
		t.Fatalf("want not_started, got %s", exam.Status)
	}
	if _, err := s.StartExam(exam.ID); err != nil {
		t.Fatalf("start: %v", err)
	}
	if _, err := s.StartExam(exam.ID); err == nil {
		t.Fatal("want re-start error")
	}
	_, err = s.SubmitExam(exam.ID, map[string]string{q1.ID: "2", q2.ID: "4"})
	if err != nil {
		t.Fatalf("submit: %v", err)
	}
	if _, err := s.SubmitExam(exam.ID, map[string]string{q1.ID: "x"}); err == nil {
		t.Fatal("want re-submit error")
	}
	sc, err := s.GradeExam(exam.ID)
	if err != nil {
		t.Fatalf("grade: %v", err)
	}
	if sc.TotalScore != 15 {
		t.Fatalf("want score 15, got %d", sc.TotalScore)
	}
	if !sc.Passed {
		t.Fatal("want passed")
	}
	if _, err := s.GradeExam(exam.ID); err == nil {
		t.Fatal("want re-grade error")
	}
}

func TestExamInvalidAnswer(t *testing.T) {
	s := newTestService()
	u := seedUser(s, "alice")
	b := seedBank(s, "题库")
	q1 := seedQuestion(s, b.ID, "1+1=?", "2", 5)
	p := seedPaper(s, b.ID, []string{q1.ID})
	exam, _ := s.CreateExam(model.Exam{PaperID: p.ID, UserID: u.ID})
	_, _ = s.StartExam(exam.ID)
	_, err := s.SubmitExam(exam.ID, map[string]string{"nope": "x"})
	if err == nil {
		t.Fatal("want invalid answer error")
	}
}

func TestExamCrossEntityValidation(t *testing.T) {
	s := newTestService()
	if _, err := s.CreateExam(model.Exam{PaperID: "nope", UserID: "u1"}); err == nil {
		t.Fatal("want missing paper error")
	}
	b := seedBank(s, "题库")
	p := seedPaper(s, b.ID, []string{})
	if _, err := s.CreateExam(model.Exam{PaperID: p.ID, UserID: "nope"}); err == nil {
		t.Fatal("want missing user error")
	}
}

func TestScoreRanking(t *testing.T) {
	s := newTestService()
	u1 := seedUser(s, "alice")
	u2 := seedUser(s, "bob")
	b := seedBank(s, "题库")
	q := seedQuestion(s, b.ID, "1+1=?", "2", 10)
	p := seedPaper(s, b.ID, []string{q.ID})
	for _, u := range []*model.User{u1, u2} {
		exam, _ := s.CreateExam(model.Exam{PaperID: p.ID, UserID: u.ID})
		_, _ = s.StartExam(exam.ID)
		_, _ = s.SubmitExam(exam.ID, map[string]string{q.ID: "2"})
		_, _ = s.GradeExam(exam.ID)
	}
	ranking, err := s.ScoreRanking(p.ID, 10)
	if err != nil {
		t.Fatalf("ranking: %v", err)
	}
	if len(ranking) != 2 {
		t.Fatalf("want 2 scores, got %d", len(ranking))
	}
}

func TestScoreReport(t *testing.T) {
	s := newTestService()
	u := seedUser(s, "alice")
	b := seedBank(s, "题库")
	q := seedQuestion(s, b.ID, "1+1=?", "2", 10)
	p := seedPaper(s, b.ID, []string{q.ID})
	exam, _ := s.CreateExam(model.Exam{PaperID: p.ID, UserID: u.ID})
	_, _ = s.StartExam(exam.ID)
	_, _ = s.SubmitExam(exam.ID, map[string]string{q.ID: "2"})
	_, _ = s.GradeExam(exam.ID)
	report, err := s.GenerateScoreReport(p.ID, 10)
	if err != nil {
		t.Fatalf("report: %v", err)
	}
	if report.TotalCount != 1 {
		t.Fatalf("want total count 1, got %d", report.TotalCount)
	}
	if report.AverageScore != 10 {
		t.Fatalf("want average 10, got %f", report.AverageScore)
	}
	if report.PassRate != 100 {
		t.Fatalf("want pass rate 100, got %f", report.PassRate)
	}
}

func TestGlobalStats(t *testing.T) {
	s := newTestService()
	_ = seedUser(s, "alice")
	_ = seedBank(s, "题库")
	stats := s.GlobalStats()
	if stats.UserCount != 1 {
		t.Fatalf("want user count 1, got %d", stats.UserCount)
	}
	if stats.BankCount != 1 {
		t.Fatalf("want bank count 1, got %d", stats.BankCount)
	}
}

func TestChangePassword(t *testing.T) {
	s := newTestService()
	u := seedUser(s, "alice")
	if err := s.ChangePassword(u.ID, "secret123", "newpass"); err != nil {
		t.Fatalf("change password: %v", err)
	}
	if _, err := s.Authenticate("alice", "secret123"); err == nil {
		t.Fatal("want old password invalid")
	}
	if _, err := s.Authenticate("alice", "newpass"); err != nil {
		t.Fatalf("auth with new password: %v", err)
	}
}

func TestExamStatusMachine(t *testing.T) {
	s := newTestService()
	u := seedUser(s, "alice")
	b := seedBank(s, "题库")
	q := seedQuestion(s, b.ID, "x", "y", 5)
	p := seedPaper(s, b.ID, []string{q.ID})
	exam, _ := s.CreateExam(model.Exam{PaperID: p.ID, UserID: u.ID})
	if _, err := s.SubmitExam(exam.ID, nil); err == nil {
		t.Fatal("not_started->submitted should fail")
	}
	if _, err := s.GradeExam(exam.ID); err == nil {
		t.Fatal("not_started->graded should fail")
	}
	_, _ = s.StartExam(exam.ID)
	if _, err := s.GradeExam(exam.ID); err == nil {
		t.Fatal("in_progress->graded should fail")
	}
}

func TestListUsersFilter(t *testing.T) {
	s := newTestService()
	seedUser(s, "alice")
	seedUser(s, "bob")
	items, total, err := s.ListUsers(model.UserFilter{Keyword: "alice"}, 1, 10)
	if err != nil || total != 1 {
		t.Fatalf("filter: total=%d err=%v", total, err)
	}
	if items[0].Username != "alice" {
		t.Fatalf("want alice, got %s", items[0].Username)
	}
}

func TestListExamsFilter(t *testing.T) {
	s := newTestService()
	u := seedUser(s, "alice")
	b := seedBank(s, "题库")
	q := seedQuestion(s, b.ID, "x", "y", 5)
	p := seedPaper(s, b.ID, []string{q.ID})
	exam, _ := s.CreateExam(model.Exam{PaperID: p.ID, UserID: u.ID})
	items, total, err := s.ListExams(model.ExamFilter{Status: model.ExamNotStarted}, 1, 10)
	if err != nil || total != 1 {
		t.Fatalf("filter: total=%d err=%v", total, err)
	}
	if items[0].ID != exam.ID {
		t.Fatalf("want exam %s, got %s", exam.ID, items[0].ID)
	}
}

func TestListScoresFilter(t *testing.T) {
	s := newTestService()
	u := seedUser(s, "alice")
	b := seedBank(s, "题库")
	q := seedQuestion(s, b.ID, "1+1=?", "2", 10)
	p := seedPaper(s, b.ID, []string{q.ID})
	exam, _ := s.CreateExam(model.Exam{PaperID: p.ID, UserID: u.ID})
	_, _ = s.StartExam(exam.ID)
	_, _ = s.SubmitExam(exam.ID, map[string]string{q.ID: "2"})
	_, _ = s.GradeExam(exam.ID)
	passed := true
	items, total, err := s.ListScores(model.ScoreFilter{Passed: &passed}, 1, 10)
	if err != nil || total != 1 {
		t.Fatalf("filter: total=%d err=%v", total, err)
	}
	if !items[0].Passed {
		t.Fatal("want passed")
	}
}

func TestPaperRequiresBank(t *testing.T) {
	s := newTestService()
	if _, err := s.CreatePaper(model.Paper{BankID: "nope", Name: "x", DurationMinutes: 10}); err == nil {
		t.Fatal("want missing bank error")
	}
}

func TestMultipleChoiceCorrect(t *testing.T) {
	s := newTestService()
	b := seedBank(s, "题库")
	q, _ := s.CreateQuestion(model.Question{
		BankID: b.ID, Type: model.QuestionTypeMultipleChoice,
		Content: "多选", Options: []string{"A", "B", "C"},
		Answer: "AB", Difficulty: model.DifficultyEasy, Score: 10,
	})
	u := seedUser(s, "alice")
	p := seedPaper(s, b.ID, []string{q.ID})
	exam, _ := s.CreateExam(model.Exam{PaperID: p.ID, UserID: u.ID})
	_, _ = s.StartExam(exam.ID)
	_, _ = s.SubmitExam(exam.ID, map[string]string{q.ID: "AB"})
	sc, _ := s.GradeExam(exam.ID)
	if sc.TotalScore != 10 {
		t.Fatalf("want score 10 for multiple choice correct, got %d", sc.TotalScore)
	}
}

func TestMultipleChoiceWrongOrder(t *testing.T) {
	s := newTestService()
	b := seedBank(s, "题库")
	q, _ := s.CreateQuestion(model.Question{
		BankID: b.ID, Type: model.QuestionTypeMultipleChoice,
		Content: "多选", Options: []string{"A", "B", "C"},
		Answer: "AB", Difficulty: model.DifficultyEasy, Score: 10,
	})
	u := seedUser(s, "alice")
	p := seedPaper(s, b.ID, []string{q.ID})
	exam, _ := s.CreateExam(model.Exam{PaperID: p.ID, UserID: u.ID})
	_, _ = s.StartExam(exam.ID)
	_, _ = s.SubmitExam(exam.ID, map[string]string{q.ID: "BA"})
	sc, _ := s.GradeExam(exam.ID)
	if sc.TotalScore != 10 {
		t.Fatalf("want score 10 for BA same as AB, got %d", sc.TotalScore)
	}
}

func TestTrueFalseQuestion(t *testing.T) {
	s := newTestService()
	b := seedBank(s, "题库")
	q, _ := s.CreateQuestion(model.Question{
		BankID: b.ID, Type: model.QuestionTypeTrueFalse,
		Content: "1+1=2", Options: []string{"对", "错"},
		Answer: "对", Difficulty: model.DifficultyEasy, Score: 5,
	})
	u := seedUser(s, "alice")
	p := seedPaper(s, b.ID, []string{q.ID})
	exam, _ := s.CreateExam(model.Exam{PaperID: p.ID, UserID: u.ID})
	_, _ = s.StartExam(exam.ID)
	_, _ = s.SubmitExam(exam.ID, map[string]string{q.ID: "对"})
	sc, _ := s.GradeExam(exam.ID)
	if sc.TotalScore != 5 {
		t.Fatalf("want score 5, got %d", sc.TotalScore)
	}
}

func TestUpdateQuestionBankCrossCheck(t *testing.T) {
	s := newTestService()
	b1 := seedBank(s, "题库1")
	b2 := seedBank(s, "题库2")
	q := seedQuestion(s, b1.ID, "x", "y", 5)
	if _, err := s.UpdateQuestion(q.ID, model.Question{BankID: b2.ID}); err != nil {
		t.Fatalf("update bank: %v", err)
	}
	if _, err := s.UpdateQuestion(q.ID, model.Question{BankID: "nope"}); err == nil {
		t.Fatal("want missing bank error")
	}
}

func TestReportEmpty(t *testing.T) {
	s := newTestService()
	b := seedBank(s, "题库")
	p := seedPaper(s, b.ID, []string{})
	report, err := s.GenerateScoreReport(p.ID, 10)
	if err != nil {
		t.Fatalf("report: %v", err)
	}
	if report.TotalCount != 0 {
		t.Fatalf("want 0, got %d", report.TotalCount)
	}
}

func TestExamAnswersOnCreate(t *testing.T) {
	s := newTestService()
	u := seedUser(s, "alice")
	b := seedBank(s, "题库")
	q := seedQuestion(s, b.ID, "x", "y", 5)
	p := seedPaper(s, b.ID, []string{q.ID})
	exam, _ := s.CreateExam(model.Exam{PaperID: p.ID, UserID: u.ID, Answers: map[string]string{q.ID: "z"}})
	if exam.Answers == nil {
		t.Fatal("want answers initialized")
	}
}
