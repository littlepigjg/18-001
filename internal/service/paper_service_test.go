package service

import (
	"testing"

	"exam-system/internal/model"
	"exam-system/internal/store"
)

// newTestStore 构建一个仅含少量题目的临时存储，用于验证自动组卷边界。
func newTestStore(t *testing.T, questions []*model.Question) *store.Store {
	t.Helper()
	dir := t.TempDir()
	st, err := store.New(dir)
	if err != nil {
		t.Fatalf("store.New: %v", err)
	}
	for _, q := range questions {
		if err := st.Question.Create(q); err != nil {
			t.Fatalf("Question.Create: %v", err)
		}
	}
	return st
}

// 自动组卷在 count 超过候选池大小时不应 panic，而应按候选池大小截断。
// 复现：候选池仅 6 道题，count=9999 会导致 pool[:req.Count] 切片越界 panic。
func TestAutoGenerate_CountExceedsPool_NoPanic(t *testing.T) {
	const poolSize = 6
	questions := make([]*model.Question, 0, poolSize)
	for i := 0; i < poolSize; i++ {
		questions = append(questions, &model.Question{
			ID:         newID("q"),
			Type:       model.QuestionSingle,
			Content:    "题目",
			Options:    []string{"A", "B"},
			Answer:     []string{"A"},
			Score:      10,
			Difficulty: 1,
			Category:   "Go语言",
		})
	}
	svc := NewPaperService(newTestStore(t, questions))

	paper, err := svc.AutoGenerate("admin", &model.AutoPaperRequest{
		Title: "越界用例",
		Count: 9999, // 远超候选池大小
	})
	if err != nil {
		t.Fatalf("AutoGenerate 返回错误: %v", err)
	}
	if len(paper.Questions) != poolSize {
		t.Fatalf("题目数 = %d，期望按候选池截断为 %d", len(paper.Questions), poolSize)
	}
}

// 自动组卷在 count 合法时应返回恰好 count 道题。
func TestAutoGenerate_CountWithinPool(t *testing.T) {
	const poolSize = 6
	questions := make([]*model.Question, 0, poolSize)
	for i := 0; i < poolSize; i++ {
		questions = append(questions, &model.Question{
			ID:         newID("q"),
			Type:       model.QuestionSingle,
			Content:    "题目",
			Options:    []string{"A", "B"},
			Answer:     []string{"A"},
			Score:      10,
			Difficulty: 1,
			Category:   "Go语言",
		})
	}
	svc := NewPaperService(newTestStore(t, questions))

	paper, err := svc.AutoGenerate("admin", &model.AutoPaperRequest{
		Title: "合法用例",
		Count: 3,
	})
	if err != nil {
		t.Fatalf("AutoGenerate 返回错误: %v", err)
	}
	if len(paper.Questions) != 3 {
		t.Fatalf("题目数 = %d，期望 3", len(paper.Questions))
	}
}

// 候选池为空时仍应返回明确的业务错误，而非 panic。
func TestAutoGenerate_EmptyPool(t *testing.T) {
	svc := NewPaperService(newTestStore(t, nil))
	_, err := svc.AutoGenerate("admin", &model.AutoPaperRequest{
		Title: "空池",
		Count: 5,
	})
	if err != ErrNoQuestions {
		t.Fatalf("err = %v，期望 %v", err, ErrNoQuestions)
	}
}
