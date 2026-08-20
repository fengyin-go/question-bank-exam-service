package model

import (
	"strings"
	"testing"
)

func TestQuestionValidateDefaults(t *testing.T) {
	q := &Question{
		BankID:  "b1",
		Content: "1+1=?",
		Options: []string{"A", "B"},
		Answer:  "A",
		Score:   5,
	}
	if err := q.Validate(); err != nil {
		t.Fatalf("validate: %v", err)
	}
	if q.Type != QuestionTypeSingleChoice {
		t.Fatalf("want default type single_choice, got %s", q.Type)
	}
	if q.Difficulty != DifficultyEasy {
		t.Fatalf("want default difficulty easy, got %s", q.Difficulty)
	}
	if q.Status != QuestionActive {
		t.Fatalf("want default status active, got %s", q.Status)
	}
}

func TestQuestionValidateErrors(t *testing.T) {
	cases := []struct {
		name  string
		q     Question
		field string
	}{
		{"empty bank", Question{Content: "x", Answer: "A", Options: []string{"A", "B"}, Score: 5}, "bank_id"},
		{"empty content", Question{BankID: "b1", Answer: "A", Options: []string{"A", "B"}, Score: 5}, "content"},
		{"empty answer", Question{BankID: "b1", Content: "x", Options: []string{"A", "B"}, Score: 5}, "answer"},
		{"bad type", Question{BankID: "b1", Content: "x", Type: "essay", Answer: "A", Options: []string{"A", "B"}, Score: 5}, "type"},
		{"bad difficulty", Question{BankID: "b1", Content: "x", Difficulty: "insane", Answer: "A", Options: []string{"A", "B"}, Score: 5}, "difficulty"},
		{"non-positive score", Question{BankID: "b1", Content: "x", Answer: "A", Options: []string{"A", "B"}, Score: 0}, "score"},
		{"bad status", Question{BankID: "b1", Content: "x", Answer: "A", Options: []string{"A", "B"}, Score: 5, Status: "deleted"}, "status"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			err := c.q.Validate()
			if err == nil {
				t.Fatalf("want error for %s", c.name)
			}
			ve, ok := err.(*ValidationError)
			if !ok {
				t.Fatalf("want ValidationError, got %T", err)
			}
			if ve.Field != c.field {
				t.Fatalf("want field %s, got %s", c.field, ve.Field)
			}
		})
	}
}

func TestQuestionValidateChoiceOptions(t *testing.T) {
	// 选择题少于 2 个选项
	q := &Question{BankID: "b1", Content: "x", Type: QuestionTypeSingleChoice,
		Options: []string{"A"}, Answer: "A", Score: 5}
	if err := q.Validate(); err == nil {
		t.Fatal("want error for single option")
	}

	// 判断题答案限定
	tf := &Question{BankID: "b1", Content: "地球是圆的", Type: QuestionTypeTrueFalse,
		Options: []string{"对", "错"}, Answer: "对", Score: 5}
	if err := tf.Validate(); err != nil {
		t.Fatalf("true/false 对 should pass: %v", err)
	}
	tfBad := &Question{BankID: "b1", Content: "地球是圆的", Type: QuestionTypeTrueFalse,
		Options: []string{"对", "错"}, Answer: "也许", Score: 5}
	if err := tfBad.Validate(); err == nil {
		t.Fatal("want error for invalid true/false answer")
	}

	// 多选题答案越界
	mcBad := &Question{BankID: "b1", Content: "多选", Type: QuestionTypeMultipleChoice,
		Options: []string{"A", "B"}, Answer: "ABC", Score: 5}
	if err := mcBad.Validate(); err == nil {
		t.Fatal("want error for answer out of range")
	}
}

func TestQuestionFilterMatch(t *testing.T) {
	q := &Question{
		BankID: "b1", Type: QuestionTypeSingleChoice, Difficulty: DifficultyHard,
		Status: QuestionActive, Content: "Go 语言编译命令",
	}
	f := QuestionFilter{BankID: "b1", Type: QuestionTypeSingleChoice,
		Difficulty: DifficultyHard, Status: QuestionActive, Keyword: "编译"}
	if !f.Match(q) {
		t.Fatal("want match")
	}
	filtered := QuestionFilter{Keyword: "不存在"}
	if filtered.Match(q) {
		t.Fatal("want no match")
	}
	multi := QuestionFilter{BankID: "b1", Difficulty: "medium"}
	if multi.Match(q) {
		t.Fatal("want no match on difficulty")
	}
}

func TestContainsChar(t *testing.T) {
	if !ContainsChar("ABC", 'a') {
		t.Fatal("want contains case-insensitive")
	}
	if ContainsChar("AB", 'z') {
		t.Fatal("want not contains")
	}
}

func TestCanTransitionExam(t *testing.T) {
	if !CanTransitionExam(ExamNotStarted, ExamInProgress) {
		t.Fatal("not_started->in_progress should be valid")
	}
	if !CanTransitionExam(ExamInProgress, ExamSubmitted) {
		t.Fatal("in_progress->submitted should be valid")
	}
	if !CanTransitionExam(ExamSubmitted, ExamGraded) {
		t.Fatal("submitted->graded should be valid")
	}
	if CanTransitionExam(ExamNotStarted, ExamSubmitted) {
		t.Fatal("not_started->submitted should be invalid")
	}
	if CanTransitionExam(ExamGraded, ExamNotStarted) {
		t.Fatal("graded->not_started should be invalid")
	}
}

func TestExamValidate(t *testing.T) {
	e := &Exam{PaperID: "p1", UserID: "u1"}
	if err := e.Validate(); err != nil {
		t.Fatalf("validate: %v", err)
	}
	if e.Status != ExamNotStarted {
		t.Fatalf("want default status not_started, got %s", e.Status)
	}
	if err := (&Exam{PaperID: "", UserID: "u1"}).Validate(); err == nil {
		t.Fatal("want error for empty paper")
	}
	if err := (&Exam{PaperID: "p1", UserID: ""}).Validate(); err == nil {
		t.Fatal("want error for empty user")
	}
	if err := (&Exam{PaperID: "p1", UserID: "u1", Status: "canceled"}).Validate(); err == nil {
		t.Fatal("want error for bad status")
	}
}

func TestExamFilterMatch(t *testing.T) {
	e := &Exam{PaperID: "p1", UserID: "u1", Status: ExamInProgress}
	if !(ExamFilter{PaperID: "p1", UserID: "u1", Status: ExamInProgress}).Match(e) {
		t.Fatal("want match")
	}
	if (ExamFilter{Status: ExamSubmitted}).Match(e) {
		t.Fatal("want no match")
	}
}

func TestPaperValidate(t *testing.T) {
	p := &Paper{BankID: "b1", Name: "期末", DurationMinutes: 60}
	if err := p.Validate(); err != nil {
		t.Fatalf("validate: %v", err)
	}
	if p.Status != PaperDraft {
		t.Fatalf("want default draft, got %s", p.Status)
	}
	if err := (&Paper{BankID: "b1", Name: "", DurationMinutes: 60}).Validate(); err == nil {
		t.Fatal("want error for empty name")
	}
	if err := (&Paper{BankID: "", Name: "x", DurationMinutes: 60}).Validate(); err == nil {
		t.Fatal("want error for empty bank")
	}
	if err := (&Paper{BankID: "b1", Name: "x", DurationMinutes: 0}).Validate(); err == nil {
		t.Fatal("want error for zero duration")
	}
	if err := (&Paper{BankID: "b1", Name: "x", DurationMinutes: 60, Status: "deleted"}).Validate(); err == nil {
		t.Fatal("want error for bad status")
	}
}

func TestBankValidate(t *testing.T) {
	b := &Bank{Name: "数学", Category: "理科"}
	if err := b.Validate(); err != nil {
		t.Fatalf("validate: %v", err)
	}
	if err := (&Bank{Name: "", Category: "理科"}).Validate(); err == nil {
		t.Fatal("want error for empty name")
	}
	if err := (&Bank{Name: "x", Category: ""}).Validate(); err == nil {
		t.Fatal("want error for empty category")
	}
}

func TestUserValidate(t *testing.T) {
	u := &User{Username: "alice"}
	if err := u.Validate(); err != nil {
		t.Fatalf("validate: %v", err)
	}
	if u.Role != RoleUser {
		t.Fatalf("want default role user, got %s", u.Role)
	}
	if err := (&User{Username: "ab"}).Validate(); err == nil {
		t.Fatal("want error for short username")
	}
	if err := (&User{Username: "alice", Role: "root"}).Validate(); err == nil {
		t.Fatal("want error for bad role")
	}
}

func TestScoreValidate(t *testing.T) {
	s := &Score{ExamID: "e1", UserID: "u1", PaperID: "p1", TotalScore: 80, MaxScore: 100}
	if err := s.Validate(); err != nil {
		t.Fatalf("validate: %v", err)
	}
	if err := (&Score{ExamID: "", UserID: "u1", PaperID: "p1", MaxScore: 100}).Validate(); err == nil {
		t.Fatal("want error for empty exam")
	}
	if err := (&Score{ExamID: "e1", UserID: "u1", PaperID: "p1", TotalScore: 120, MaxScore: 100}).Validate(); err == nil {
		t.Fatal("want error for score exceeding max")
	}
}

func TestQuestionSelectionValidate(t *testing.T) {
	s := QuestionSelection{Type: QuestionTypeSingleChoice, Difficulty: DifficultyEasy, Count: 5}
	if err := s.Validate(); err != nil {
		t.Fatalf("validate: %v", err)
	}
	if err := (QuestionSelection{Type: "essay", Difficulty: DifficultyEasy, Count: 5}).Validate(); err == nil {
		t.Fatal("want error for bad type")
	}
	if err := (QuestionSelection{Type: QuestionTypeSingleChoice, Difficulty: DifficultyEasy, Count: 0}).Validate(); err == nil {
		t.Fatal("want error for zero count")
	}
}

func TestExamPaperValidate(t *testing.T) {
	p := &ExamPaper{
		PaperID: "p1", BankID: "b1", Name: "快照", Total: 10, Duration: 30,
		Questions: []*PaperQuestion{{QuestionID: "q1", Score: 10}},
	}
	if err := p.Validate(); err != nil {
		t.Fatalf("validate: %v", err)
	}
	if err := (&ExamPaper{PaperID: "p1", Name: "x", Total: 10, Duration: 30}).Validate(); err == nil {
		t.Fatal("want error for empty questions")
	}
}

func TestExamAnswerValidate(t *testing.T) {
	a := &ExamAnswer{ExamID: "e1", QuestionID: "q1", Score: 5, MaxScore: 5}
	if err := a.Validate(); err != nil {
		t.Fatalf("validate: %v", err)
	}
	if err := (&ExamAnswer{ExamID: "", QuestionID: "q1", Score: 5, MaxScore: 5}).Validate(); err == nil {
		t.Fatal("want error for empty exam")
	}
	if err := (&ExamAnswer{ExamID: "e1", QuestionID: "q1", Score: 8, MaxScore: 5}).Validate(); err == nil {
		t.Fatal("want error for score exceeding max")
	}
}

func TestValidationErrorString(t *testing.T) {
	err := NewValidationError("field", "错误信息")
	if !strings.Contains(err.Error(), "field") || !strings.Contains(err.Error(), "错误信息") {
		t.Fatalf("unexpected error string: %s", err.Error())
	}
	if !IsValidationError(err) {
		t.Fatal("want is validation error")
	}
	if IsValidationError(NewValidationError("", "x")) == false {
		t.Fatal("empty field still validation error")
	}
	if IsValidationError(nil) {
		t.Fatal("nil is not validation error")
	}
}

func TestTrueFalseEnglishAnswer(t *testing.T) {
	// 判断题也允许 true/false 英文答案
	q := &Question{BankID: "b1", Content: "1+1=2", Type: QuestionTypeTrueFalse,
		Options: []string{"true", "false"}, Answer: "true", Score: 5}
	if err := q.Validate(); err != nil {
		t.Fatalf("english true answer should pass: %v", err)
	}
	// 非法判断题答案仍被拒绝
	bad := &Question{BankID: "b1", Content: "1+1=2", Type: QuestionTypeTrueFalse,
		Options: []string{"对", "错"}, Answer: "maybe", Score: 5}
	if err := bad.Validate(); err == nil {
		t.Fatal("want error for invalid true/false answer")
	}
}

func TestMultipleChoiceEnglishAnswer(t *testing.T) {
	// 多选题小写答案合法，且越界被拒
	lower := &Question{BankID: "b1", Content: "多选", Type: QuestionTypeMultipleChoice,
		Options: []string{"A", "B", "C"}, Answer: "ab", Score: 5}
	if err := lower.Validate(); err != nil {
		t.Fatalf("lowercase answer should pass: %v", err)
	}
	outOfRange := &Question{BankID: "b1", Content: "多选", Type: QuestionTypeMultipleChoice,
		Options: []string{"A", "B"}, Answer: "AC", Score: 5}
	if err := outOfRange.Validate(); err == nil {
		t.Fatal("want error for answer out of range")
	}
}