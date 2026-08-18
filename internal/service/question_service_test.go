package service

import (
	"errors"
	"testing"

	"exam-system/internal/model"
	"exam-system/internal/store"
)

// validCreateReq 返回一份通过校验的题目请求，用于测试。
func validCreateReq() *model.CreateQuestionRequest {
	return &model.CreateQuestionRequest{
		Type:       model.QuestionSingle,
		Content:    "1+1=?",
		Options:    []string{"1", "2", "3", "4"},
		Answer:     []string{"2"},
		Score:      5,
		Difficulty: 1,
		Category:   "math",
		Tags:       []string{"基础"},
	}
}

// newTestQuestionService 用临时目录构造一个独立的题库服务。
func newTestQuestionService(t *testing.T) *QuestionService {
	t.Helper()
	s, err := store.New(t.TempDir())
	if err != nil {
		t.Fatalf("store.New: %v", err)
	}
	return NewQuestionService(s)
}

// TestUpdateQuestion_NotFoundNoPanic 验证更新不存在的题目时返回 ErrQuestionNotFound，
// 而不是触发 nil 指针解引用 panic。
func TestUpdateQuestion_NotFoundNoPanic(t *testing.T) {
	svc := newTestQuestionService(t)

	// 用 recover 兜底：修复前这里会 panic，测试会失败；修复后应正常返回错误。
	defer func() {
		if r := recover(); r != nil {
			t.Fatalf("更新不存在的题目不应 panic，但发生 panic: %v", r)
		}
	}()

	_, err := svc.UpdateQuestion("not-exist-id", validCreateReq())
	if !errors.Is(err, ErrQuestionNotFound) {
		t.Fatalf("期望错误 ErrQuestionNotFound，实际: %v", err)
	}
}

// TestUpdateQuestion_ExistingSucceeds 验证更新已存在的题目仍然成功，回归保护。
func TestUpdateQuestion_ExistingSucceeds(t *testing.T) {
	svc := newTestQuestionService(t)

	created, err := svc.CreateQuestion(validCreateReq())
	if err != nil {
		t.Fatalf("CreateQuestion: %v", err)
	}

	req := validCreateReq()
	req.Content = "2+2=?"
	req.Answer = []string{"4"}
	updated, err := svc.UpdateQuestion(created.ID, req)
	if err != nil {
		t.Fatalf("UpdateQuestion: %v", err)
	}
	if updated.Content != "2+2=?" {
		t.Fatalf("期望内容已更新为 '2+2=?'，实际: %s", updated.Content)
	}
	if updated.ID != created.ID {
		t.Fatalf("ID 不应改变")
	}
}
