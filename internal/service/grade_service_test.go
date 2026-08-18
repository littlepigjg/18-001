package service

import (
	"testing"

	"exam-system/internal/model"
)

// TestCompareAnswerMismatchLength 作用答数量与标准答案数量不一致时应判错，且不得 panic。
func TestCompareAnswerMismatchLength(t *testing.T) {
	q := &model.Question{
		ID:     "q1",
		Type:    model.QuestionMultiple,
		Answer: []string{"A", "B", "C"},
	}

	// 标准答案 3 个，仅提交 1 个 -> 不得 panic，判错。
	if got := compareAnswer(q, []string{"A"}); got {
		t.Fatalf("少提交应判错，got true")
	}
	// 标准答案 3 个，提交多于 3 个 -> 不得 panic，判错。
	if got := compareAnswer(q, []string{"A", "B", "C", "D"}); got {
		t.Fatalf("多提交应判错，got true")
	}
	// 标准答案 3 个，提交 2 个 -> 不得 panic，判错。
	if got := compareAnswer(q, []string{"A", "B"}); got {
		t.Fatalf("数量不一致应判错，got true")
	}
	// 数量一致且内容一致 -> 判对。
	if got := compareAnswer(q, []string{"C", "A", "B"}); !got {
		t.Fatalf("作答正确应判对，got false")
	}
	// 数量一致但内容不同 -> 判错。
	if got := compareAnswer(q, []string{"A", "B", "X"}); got {
		t.Fatalf("作答错误应判错，got true")
	}
}

// TestCompareAnswerSingle 单选/判断题作答。
func TestCompareAnswerSingle(t *testing.T) {
	q := &model.Question{ID: "q2", Type: model.QuestionSingle, Answer: []string{"A"}}
	if !compareAnswer(q, []string{"A"}) {
		t.Fatalf("单选正确应判对")
	}
	if compareAnswer(q, []string{"B"}) {
		t.Fatalf("单选错误应判错")
	}
	// 空作答不得 panic，判错。
	if compareAnswer(q, []string{}) {
		t.Fatalf("空作答应判错")
	}
}
