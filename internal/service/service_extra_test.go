package service

import (
	"testing"

	"exam/internal/model"
)

// seedQuestionType 支持指定题型/难度的题目播种。
func seedQuestionType(s *Service, bankID, qType, difficulty, answer string, score int) *model.Question {
	q, err := s.CreateQuestion(model.Question{
		BankID: bankID, Type: qType,
		Content: "题目" + answer + difficulty, Options: []string{"A", "B", "C", "D"},
		Answer: answer, Difficulty: difficulty, Score: score,
	})
	if err != nil {
		panic(err)
	}
	return q
}

// runExamFlow 完整跑一次考试闭环，返回分数。
func runExamFlow(s *Service, u *model.User, p *model.Paper, answers map[string]string) (*model.Exam, *model.Score) {
	exam, err := s.CreateExam(model.Exam{PaperID: p.ID, UserID: u.ID})
	if err != nil {
		panic(err)
	}
	if _, err := s.StartExam(exam.ID); err != nil {
		panic(err)
	}
	if _, err := s.SubmitExam(exam.ID, answers); err != nil {
		panic(err)
	}
	sc, err := s.GradeExam(exam.ID)
	if err != nil {
		panic(err)
	}
	return exam, sc
}

func TestGeneratePaperBySelections(t *testing.T) {
	s := newTestService()
	b := seedBank(s, "题库")
	// 2 道单选 easy + 1 道判断 hard
	seedQuestionType(s, b.ID, model.QuestionTypeSingleChoice, model.DifficultyEasy, "A", 5)
	seedQuestionType(s, b.ID, model.QuestionTypeSingleChoice, model.DifficultyEasy, "B", 5)
	seedQuestionType(s, b.ID, model.QuestionTypeTrueFalse, model.DifficultyHard, "对", 10)

	p, err := s.GeneratePaperBySelections(b.ID, "综合卷", "", 30, []model.QuestionSelection{
		{Type: model.QuestionTypeSingleChoice, Difficulty: model.DifficultyEasy, Count: 2},
		{Type: model.QuestionTypeTrueFalse, Difficulty: model.DifficultyHard, Count: 1},
	})
	if err != nil {
		t.Fatalf("generate: %v", err)
	}
	if len(p.QuestionIDs) != 3 {
		t.Fatalf("want 3 questions, got %d", len(p.QuestionIDs))
	}
	if p.TotalScore != 20 {
		t.Fatalf("want total 20, got %d", p.TotalScore)
	}

	// 数量超过匹配题目应报错
	if _, err := s.GeneratePaperBySelections(b.ID, "超量", "", 30, []model.QuestionSelection{
		{Type: model.QuestionTypeTrueFalse, Difficulty: model.DifficultyHard, Count: 2},
	}); err == nil {
		t.Fatal("want insufficient selection error")
	}

	// 空选单应报错
	if _, err := s.GeneratePaperBySelections(b.ID, "空", "", 30, nil); err == nil {
		t.Fatal("want empty selections error")
	}

	// 非法题型应报错
	if _, err := s.GeneratePaperBySelections(b.ID, "坏", "", 30, []model.QuestionSelection{
		{Type: "essay", Count: 1},
	}); err == nil {
		t.Fatal("want bad type error")
	}
}

func TestGeneratePaperDifficultyFilter(t *testing.T) {
	s := newTestService()
	b := seedBank(s, "题库")
	seedQuestionType(s, b.ID, model.QuestionTypeSingleChoice, model.DifficultyEasy, "A", 5)
	seedQuestionType(s, b.ID, model.QuestionTypeSingleChoice, model.DifficultyEasy, "B", 5)
	seedQuestionType(s, b.ID, model.QuestionTypeSingleChoice, model.DifficultyHard, "C", 10)
	seedQuestionType(s, b.ID, model.QuestionTypeSingleChoice, model.DifficultyHard, "D", 10)
	seedQuestionType(s, b.ID, model.QuestionTypeSingleChoice, model.DifficultyMedium, "E", 8)

	// 只抽 hard，应得到 2 道
	p, err := s.GeneratePaper(b.ID, "难题卷", "", 2, 30, model.DifficultyHard)
	if err != nil {
		t.Fatalf("generate: %v", err)
	}
	if len(p.QuestionIDs) != 2 {
		t.Fatalf("want 2, got %d", len(p.QuestionIDs))
	}
	// 抽 3 道 hard 应不足
	if _, err := s.GeneratePaper(b.ID, "难题卷", "", 3, 30, model.DifficultyHard); err == nil {
		t.Fatal("want insufficient hard questions error")
	}
}

func TestPublishAndArchivePaper(t *testing.T) {
	s := newTestService()
	b := seedBank(s, "题库")
	q := seedQuestion(s, b.ID, "1+1=?", "2", 5)
	p, err := s.CreatePaper(model.Paper{BankID: b.ID, Name: "草稿卷", DurationMinutes: 30, QuestionIDs: []string{q.ID}})
	if err != nil {
		t.Fatalf("create: %v", err)
	}
	if p.Status != model.PaperDraft {
		t.Fatalf("want draft, got %s", p.Status)
	}
	// 草稿不可归档
	if _, err := s.ArchivePaper(p.ID); err == nil {
		t.Fatal("draft->archived should fail")
	}
	published, err := s.PublishPaper(p.ID)
	if err != nil {
		t.Fatalf("publish: %v", err)
	}
	if published.Status != model.PaperPublished {
		t.Fatalf("want published, got %s", published.Status)
	}
	// 重复发布应失败
	if _, err := s.PublishPaper(p.ID); err == nil {
		t.Fatal("re-publish should fail")
	}
	if _, err := s.ArchivePaper(p.ID); err != nil {
		t.Fatalf("archive: %v", err)
	}
	if _, err := s.ArchivePaper(p.ID); err == nil {
		t.Fatal("re-archive should fail")
	}
}

func TestPublishPaperRequiresQuestions(t *testing.T) {
	s := newTestService()
	b := seedBank(s, "题库")
	p, _ := s.CreatePaper(model.Paper{BankID: b.ID, Name: "空卷", DurationMinutes: 30})
	if _, err := s.PublishPaper(p.ID); err == nil {
		t.Fatal("publish empty paper should fail")
	}
}

func TestSnapshotPaper(t *testing.T) {
	s := newTestService()
	b := seedBank(s, "题库")
	q1 := seedQuestion(s, b.ID, "1+1=?", "2", 5)
	q2 := seedQuestion(s, b.ID, "2+2=?", "4", 10)
	p, err := s.CreatePaper(model.Paper{BankID: b.ID, Name: "期末", DurationMinutes: 60, QuestionIDs: []string{q1.ID, q2.ID}})
	if err != nil {
		t.Fatalf("create: %v", err)
	}
	if _, err := s.PublishPaper(p.ID); err != nil {
		t.Fatalf("publish: %v", err)
	}
	snap, err := s.SnapshotPaper(p.ID)
	if err != nil {
		t.Fatalf("snapshot: %v", err)
	}
	if snap.Total != 15 || len(snap.Questions) != 2 {
		t.Fatalf("snapshot total=%d questions=%d", snap.Total, len(snap.Questions))
	}
	// 幂等：重复快照返回同一个
	snap2, err := s.SnapshotPaper(p.ID)
	if err != nil || snap2.ID != snap.ID {
		t.Fatalf("idempotent snapshot failed: %v", err)
	}
}

func TestSnapshotPaperRequiresPublished(t *testing.T) {
	s := newTestService()
	b := seedBank(s, "题库")
	p, _ := s.CreatePaper(model.Paper{BankID: b.ID, Name: "草稿", DurationMinutes: 30})
	if _, err := s.SnapshotPaper(p.ID); err == nil {
		t.Fatal("snapshot draft should fail")
	}
}

func TestGetPaperDetail(t *testing.T) {
	s := newTestService()
	b := seedBank(s, "题库")
	q1 := seedQuestion(s, b.ID, "1+1=?", "2", 5)
	p := seedPaper(s, b.ID, []string{q1.ID})
	detail, err := s.GetPaperDetail(p.ID, false)
	if err != nil {
		t.Fatalf("detail: %v", err)
	}
	if len(detail.Items) != 1 || detail.Items[0].Content != "1+1=?" {
		t.Fatalf("unexpected detail items: %+v", detail.Items)
	}
	if detail.WithAnswer {
		t.Fatal("want no answer")
	}
	withAns, err := s.GetPaperDetail(p.ID, true)
	if err != nil {
		t.Fatalf("detail with answer: %v", err)
	}
	if len(withAns.Answers) != 1 || withAns.Answers[0] != "2" {
		t.Fatalf("want answer 2, got %+v", withAns.Answers)
	}
}

func TestGetBankDetail(t *testing.T) {
	s := newTestService()
	b := seedBank(s, "数学")
	seedQuestionType(s, b.ID, model.QuestionTypeSingleChoice, model.DifficultyEasy, "A", 5)
	seedQuestionType(s, b.ID, model.QuestionTypeSingleChoice, model.DifficultyEasy, "B", 5)
	seedQuestionType(s, b.ID, model.QuestionTypeTrueFalse, model.DifficultyHard, "对", 10)
	detail, err := s.GetBankDetail(b.ID)
	if err != nil {
		t.Fatalf("detail: %v", err)
	}
	if detail.QuestionCount != 3 || detail.ActiveCount != 3 {
		t.Fatalf("counts: total=%d active=%d", detail.QuestionCount, detail.ActiveCount)
	}
	if detail.TypeBreakdown[model.QuestionTypeSingleChoice] != 2 {
		t.Fatalf("want 2 single choice, got %d", detail.TypeBreakdown[model.QuestionTypeSingleChoice])
	}
	if detail.DifficultyCount[model.DifficultyHard] != 1 {
		t.Fatalf("want 1 hard, got %d", detail.DifficultyCount[model.DifficultyHard])
	}
	// 停用题目不计入 active
	q, _ := s.UpdateQuestion(seedQuestion(s, b.ID, "停用", "C", 5).ID, model.Question{Status: model.QuestionInactive})
	_ = q
	detail2, _ := s.GetBankDetail(b.ID)
	if detail2.ActiveCount != 3 {
		t.Fatalf("want active 3, got %d", detail2.ActiveCount)
	}
}

func TestGetExamAnswers(t *testing.T) {
	s := newTestService()
	u := seedUser(s, "alice")
	b := seedBank(s, "题库")
	q1 := seedQuestion(s, b.ID, "1+1=?", "2", 5)
	q2 := seedQuestion(s, b.ID, "2+2=?", "4", 10)
	p := seedPaper(s, b.ID, []string{q1.ID, q2.ID})
	exam, _ := runExamFlow(s, u, p, map[string]string{q1.ID: "2", q2.ID: "5"})
	view, err := s.GetExamAnswers(exam.ID)
	if err != nil {
		t.Fatalf("get answers: %v", err)
	}
	if view.Score != 5 || view.Max != 15 {
		t.Fatalf("score=%d max=%d", view.Score, view.Max)
	}
	if len(view.Details) != 2 {
		t.Fatalf("want 2 details, got %d", len(view.Details))
	}
	if view.Details[0].Correct != "正确" || view.Details[1].Correct != "错误" {
		t.Fatalf("unexpected correctness: %s %s", view.Details[0].Correct, view.Details[1].Correct)
	}
	if view.Details[0].Score != 5 || view.Details[1].Score != 0 {
		t.Fatalf("unexpected scores: %d %d", view.Details[0].Score, view.Details[1].Score)
	}
}

func TestGetQuestionStats(t *testing.T) {
	s := newTestService()
	u1 := seedUser(s, "alice")
	u2 := seedUser(s, "bob")
	b := seedBank(s, "题库")
	q1 := seedQuestion(s, b.ID, "1+1=?", "2", 5)
	q2 := seedQuestion(s, b.ID, "2+2=?", "4", 10)
	p := seedPaper(s, b.ID, []string{q1.ID, q2.ID})

	// u1 两题全对，u2 只对 q1
	runExamFlow(s, u1, p, map[string]string{q1.ID: "2", q2.ID: "4"})
	runExamFlow(s, u2, p, map[string]string{q1.ID: "2", q2.ID: "5"})

	report, err := s.GetQuestionStats(p.ID)
	if err != nil {
		t.Fatalf("stats: %v", err)
	}
	if len(report.Items) != 2 {
		t.Fatalf("want 2 items, got %d", len(report.Items))
	}
	// 正确率升序：q2(50%) 在 q1(100%) 前
	if report.Items[0].QuestionID != q2.ID {
		t.Fatalf("want weakest first, got %s", report.Items[0].QuestionID)
	}
	if report.Items[0].Total != 2 || report.Items[0].Correct != 1 {
		t.Fatalf("q2 stats: total=%d correct=%d", report.Items[0].Total, report.Items[0].Correct)
	}
	if report.Items[1].Correct != 2 {
		t.Fatalf("q1 correct want 2, got %d", report.Items[1].Correct)
	}
}

func TestAverageScoreByUser(t *testing.T) {
	s := newTestService()
	u := seedUser(s, "alice")
	// 无成绩用户
	avg, err := s.AverageScoreByUser(u.ID)
	if err != nil || avg != 0 {
		t.Fatalf("empty: avg=%f err=%v", avg, err)
	}
	// 用户不存在
	if _, err := s.AverageScoreByUser("nope"); err == nil {
		t.Fatal("want missing user error")
	}
	b := seedBank(s, "题库")
	q1 := seedQuestion(s, b.ID, "1+1=?", "2", 10)
	q2 := seedQuestion(s, b.ID, "2+2=?", "4", 20)
	p := seedPaper(s, b.ID, []string{q1.ID, q2.ID})
	runExamFlow(s, u, p, map[string]string{q1.ID: "2", q2.ID: "4"}) // 30
	runExamFlow(s, u, p, map[string]string{q1.ID: "2", q2.ID: "x"}) // 10
	avg, err = s.AverageScoreByUser(u.ID)
	if err != nil {
		t.Fatalf("avg: %v", err)
	}
	if avg != 20 {
		t.Fatalf("want 20, got %f", avg)
	}
}

func TestUserScoreReport(t *testing.T) {
	s := newTestService()
	u1 := seedUser(s, "alice")
	u2 := seedUser(s, "bob")
	b := seedBank(s, "题库")
	q := seedQuestion(s, b.ID, "1+1=?", "2", 10)
	p := seedPaper(s, b.ID, []string{q.ID})
	runExamFlow(s, u1, p, map[string]string{q.ID: "2"})  // 10 分 及格
	runExamFlow(s, u1, p, map[string]string{q.ID: "3"})  // 0 分
	runExamFlow(s, u2, p, map[string]string{q.ID: "2"})  // 10 分 及格

	report, err := s.GenerateUserReport()
	if err != nil {
		t.Fatalf("report: %v", err)
	}
	if len(report.Items) != 2 {
		t.Fatalf("want 2 users, got %d", len(report.Items))
	}
	// 按平均分降序：u1(5) 在 u2(10) 前？
	for _, it := range report.Items {
		if it.UserID == u1.ID {
			if it.ExamCount != 2 || it.AverageScore != 5 || it.PassCount != 1 {
				t.Fatalf("u1: %+v", it)
			}
		}
		if it.UserID == u2.ID {
			if it.ExamCount != 1 || it.AverageScore != 10 || it.PassRate != 100 {
				t.Fatalf("u2: %+v", it)
			}
		}
	}
}

func TestPaperReportList(t *testing.T) {
	s := newTestService()
	u := seedUser(s, "alice")
	b := seedBank(s, "题库")
	q := seedQuestion(s, b.ID, "1+1=?", "2", 10)
	p := seedPaper(s, b.ID, []string{q.ID})
	runExamFlow(s, u, p, map[string]string{q.ID: "2"})
	runExamFlow(s, u, p, map[string]string{q.ID: "3"})

	report, err := s.GeneratePaperReport()
	if err != nil {
		t.Fatalf("report: %v", err)
	}
	if len(report.Items) != 1 {
		t.Fatalf("want 1 paper, got %d", len(report.Items))
	}
	r := report.Items[0]
	if r.ExamCount != 2 || r.AverageScore != 5 || r.MaxScore != 10 {
		t.Fatalf("unexpected: %+v", r)
	}
}

func TestGenerateScoreReportTopN(t *testing.T) {
	s := newTestService()
	b := seedBank(s, "题库")
	q := seedQuestion(s, b.ID, "1+1=?", "2", 10)
	p := seedPaper(s, b.ID, []string{q.ID})
	for i := 0; i < 5; i++ {
		u := seedUser(s, "user"+string(rune('a'+i)))
		runExamFlow(s, u, p, map[string]string{q.ID: "2"})
	}
	report, err := s.GenerateScoreReport(p.ID, 3)
	if err != nil {
		t.Fatalf("report: %v", err)
	}
	if report.TotalCount != 5 {
		t.Fatalf("want 5, got %d", report.TotalCount)
	}
	if len(report.TopN) != 3 {
		t.Fatalf("want top 3, got %d", len(report.TopN))
	}
	if report.MaxScore != 10 || report.MinScore != 10 {
		t.Fatalf("max=%d min=%d", report.MaxScore, report.MinScore)
	}
}

func TestSaveExamAnswersAndCount(t *testing.T) {
	s := newTestService()
	err := s.SaveExamAnswers(ExamAnswerInput{
		ExamID: "e1", UserID: "u1", PaperID: "p1",
		Answers:    map[string]string{"q1": "A", "q2": "B"},
		Judgement:  map[string]int{"q1": 5, "q2": 0},
		MaxByQ:     map[string]int{"q1": 5, "q2": 5},
		TotalScore: 5, MaxScore: 10,
	})
	if err != nil {
		t.Fatalf("save: %v", err)
	}
	if s.store.CountCorrectAnswersByExam("e1") != 1 {
		t.Fatalf("want 1 correct, got %d", s.store.CountCorrectAnswersByExam("e1"))
	}
	if len(s.store.ListExamAnswersByExam("e1")) != 2 {
		t.Fatalf("want 2 answers, got %d", len(s.store.ListExamAnswersByExam("e1")))
	}
}

func TestSaveExamAnswersValidation(t *testing.T) {
	s := newTestService()
	// 得分超过满分应报错
	err := s.SaveExamAnswers(ExamAnswerInput{
		ExamID: "e1", UserID: "u1", PaperID: "p1",
		Answers: map[string]string{"q1": "A"}, Judgement: map[string]int{"q1": 9},
		MaxByQ: map[string]int{"q1": 5}, TotalScore: 9, MaxScore: 5,
	})
	if err == nil {
		t.Fatal("want validation error for score > max")
	}
}

func TestScoreRankingLimit(t *testing.T) {
	s := newTestService()
	b := seedBank(s, "题库")
	q := seedQuestion(s, b.ID, "1+1=?", "2", 10)
	p := seedPaper(s, b.ID, []string{q.ID})
	for i := 0; i < 5; i++ {
		u := seedUser(s, "user"+string(rune('a'+i)))
		runExamFlow(s, u, p, map[string]string{q.ID: "2"})
	}
	ranking, err := s.ScoreRanking(p.ID, 2)
	if err != nil {
		t.Fatalf("ranking: %v", err)
	}
	if len(ranking) != 2 {
		t.Fatalf("want 2, got %d", len(ranking))
	}
}

func TestFillBlankCorrectAndWrong(t *testing.T) {
	s := newTestService()
	b := seedBank(s, "题库")
	// 填空精确匹配
	q, _ := s.CreateQuestion(model.Question{
		BankID: b.ID, Type: model.QuestionTypeFillBlank,
		Content: "1+1=___", Answer: "2", Difficulty: model.DifficultyEasy, Score: 5,
	})
	u := seedUser(s, "alice")
	p := seedPaper(s, b.ID, []string{q.ID})
	_, sc := runExamFlow(s, u, p, map[string]string{q.ID: "2"})
	if sc.TotalScore != 5 {
		t.Fatalf("want 5, got %d", sc.TotalScore)
	}
	_, sc2 := runExamFlow(s, u, p, map[string]string{q.ID: "3"})
	if sc2.TotalScore != 0 {
		t.Fatalf("want 0, got %d", sc2.TotalScore)
	}
}

func TestIsCorrectHelpers(t *testing.T) {
	q := &model.Question{Type: model.QuestionTypeMultipleChoice, Answer: "AB"}
	if !isCorrect(q, "ba") {
		t.Fatal("want BA == AB correct")
	}
	if isCorrect(q, "AC") {
		t.Fatal("AC should be wrong")
	}
	single := &model.Question{Type: model.QuestionTypeSingleChoice, Answer: "A"}
	if isCorrect(single, "a") {
		t.Fatal("single choice should be case-sensitive exact")
	}
	if normalizeAnswer("CAB") != normalizeAnswer("abc") {
		t.Fatal("normalize should canonicalize and sort")
	}
}

func TestListPapersFilter(t *testing.T) {
	s := newTestService()
	b := seedBank(s, "题库")
	seedPaper(s, b.ID, []string{})
	items, total, err := s.ListPapers(model.PaperFilter{Keyword: "测试卷"}, 1, 10)
	if err != nil || total != 1 {
		t.Fatalf("filter: total=%d err=%v", total, err)
	}
	if items[0].Name != "测试卷" {
		t.Fatalf("unexpected name: %s", items[0].Name)
	}
}

func TestListScoresEmptyPage(t *testing.T) {
	s := newTestService()
	items, total, err := s.ListScores(model.ScoreFilter{}, 2, 10)
	if err != nil || total != 0 {
		t.Fatalf("want empty, got total=%d err=%v", total, err)
	}
	if len(items) != 0 {
		t.Fatalf("want 0 items, got %d", len(items))
	}
}

func TestListBanksFilter(t *testing.T) {
	s := newTestService()
	seedBank(s, "数学")
	seedBank(s, "英语")
	_, total, err := s.ListBanks(model.BankFilter{Category: "测试"}, 1, 10)
	if err != nil || total != 2 {
		t.Fatalf("filter: total=%d err=%v", total, err)
	}
	items2, _, _ := s.ListBanks(model.BankFilter{Keyword: "数学"}, 1, 10)
	if len(items2) != 1 {
		t.Fatalf("want 1, got %d", len(items2))
	}
}

func TestBatchImportQuestions(t *testing.T) {
	s := newTestService()
	b := seedBank(s, "题库")
	result, err := s.BatchImportQuestions([]model.Question{
		{BankID: b.ID, Type: model.QuestionTypeSingleChoice, Content: "1+1=?", Options: []string{"2", "3"}, Answer: "2", Score: 5},
		{BankID: b.ID, Type: model.QuestionTypeSingleChoice, Content: "2+2=?", Options: []string{"4", "5"}, Answer: "4", Score: 5},
		{Type: model.QuestionTypeSingleChoice, Content: "无题库", Options: []string{"A", "B"}, Answer: "A", Score: 5},
	})
	if err != nil {
		t.Fatalf("import: %v", err)
	}
	if len(result.Success) != 2 || len(result.Failed) != 1 {
		t.Fatalf("success=%d failed=%d", len(result.Success), len(result.Failed))
	}
	if result.Failed[0].Index != 2 {
		t.Fatalf("want failed index 2, got %d", result.Failed[0].Index)
	}
}

func TestBatchImportEmpty(t *testing.T) {
	s := newTestService()
	if _, err := s.BatchImportQuestions([]model.Question{}); err == nil {
		t.Fatal("want empty list error")
	}
}

func TestListQuestionTypes(t *testing.T) {
	s := newTestService()
	types := s.ListQuestionTypes()
	if len(types) != 4 {
		t.Fatalf("want 4 types, got %d", len(types))
	}
	found := false
	for _, qtype := range types {
		if qtype == model.QuestionTypeMultipleChoice {
			found = true
		}
	}
	if !found {
		t.Fatal("want multiple_choice in types")
	}
}

func TestExamViewAfterGrade(t *testing.T) {
	s := newTestService()
	u := seedUser(s, "alice")
	b := seedBank(s, "题库")
	q := seedQuestion(s, b.ID, "1+1=?", "2", 10)
	p := seedPaper(s, b.ID, []string{q.ID})
	exam, _ := runExamFlow(s, u, p, map[string]string{q.ID: "2"})

	view, err := s.GetExamView(exam.ID)
	if err != nil {
		t.Fatalf("view: %v", err)
	}
	if view.PaperName != "测试卷" {
		t.Fatalf("want 测试卷, got %s", view.PaperName)
	}
	if view.MaxScore != 10 || view.TotalScore != 10 {
		t.Fatalf("want 10/10, got %d/%d", view.TotalScore, view.MaxScore)
	}
	if !view.Passed || view.Percentage != 100 {
		t.Fatalf("want passed 100%%, got %+v", view)
	}
	if view.Answers != 1 {
		t.Fatalf("want 1 answer, got %d", view.Answers)
	}
}

func TestListExamViewsPaging(t *testing.T) {
	s := newTestService()
	u := seedUser(s, "alice")
	b := seedBank(s, "题库")
	q := seedQuestion(s, b.ID, "1+1=?", "2", 5)
	p := seedPaper(s, b.ID, []string{q.ID})
	for i := 0; i < 3; i++ {
		exam, _ := s.CreateExam(model.Exam{PaperID: p.ID, UserID: u.ID})
		_ = exam
	}
	items, total, err := s.ListExamViews(model.ExamFilter{UserID: u.ID}, 1, 2)
	if err != nil {
		t.Fatalf("list: %v", err)
	}
	if total != 3 || len(items) != 2 {
		t.Fatalf("want total 3 / 2 items, got %d/%d", total, len(items))
	}
	if items[0].PaperName != "测试卷" {
		t.Fatalf("want paper name, got %s", items[0].PaperName)
	}
}

func TestScoreReportBuckets(t *testing.T) {
	s := newTestService()
	b := seedBank(s, "题库")
	// 满分 20 的试卷
	q1 := seedQuestion(s, b.ID, "1+1=?", "2", 10)
	q2 := seedQuestion(s, b.ID, "2+2=?", "4", 10)
	p := seedPaper(s, b.ID, []string{q1.ID, q2.ID})
	// 满分答对 -> 100%
	u1 := seedUser(s, "alice")
	runExamFlow(s, u1, p, map[string]string{q1.ID: "2", q2.ID: "4"})
	// 半对 -> 50%
	u2 := seedUser(s, "bob")
	runExamFlow(s, u2, p, map[string]string{q1.ID: "2", q2.ID: "5"})
	report, err := s.GenerateScoreReport(p.ID, 10)
	if err != nil {
		t.Fatalf("report: %v", err)
	}
	if len(report.Buckets) != 11 {
		t.Fatalf("want 11 buckets, got %d", len(report.Buckets))
	}
	// 100% 桶 1 人，50-59% 桶 1 人
	if report.Buckets[10].Count != 1 {
		t.Fatalf("want 1 in 100%% bucket, got %d", report.Buckets[10].Count)
	}
	if report.Buckets[5].Count != 1 {
		t.Fatalf("want 1 in 50-59%% bucket, got %d", report.Buckets[5].Count)
	}
	// 空报表也有 11 个桶
	empty, err := s.GenerateScoreReport(p.ID, 10)
	_ = empty
	_ = err
	p2 := seedPaper(s, b.ID, []string{})
	emptyReport, err := s.GenerateScoreReport(p2.ID, 10)
	if err != nil {
		t.Fatalf("empty report: %v", err)
	}
	if len(emptyReport.Buckets) != 11 || emptyReport.TotalCount != 0 {
		t.Fatalf("want empty buckets 11/0, got %d/%d", len(emptyReport.Buckets), emptyReport.TotalCount)
	}
}
