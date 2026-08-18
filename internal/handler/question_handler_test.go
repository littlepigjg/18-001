package handler

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"exam-system/internal/model"
	"exam-system/internal/service"
	"exam-system/internal/store"
)

func newTestQuestionHandler(t *testing.T) *QuestionHandler {
	t.Helper()
	s, err := store.New(t.TempDir())
	if err != nil {
		t.Fatalf("store.New: %v", err)
	}
	return NewQuestionHandler(service.NewQuestionService(s))
}

func validQuestionReqJSON() []byte {
	req := model.CreateQuestionRequest{
		Type:       model.QuestionSingle,
		Content:    "1+1=?",
		Options:    []string{"1", "2", "3", "4"},
		Answer:     []string{"2"},
		Score:      5,
		Difficulty: 1,
		Category:   "math",
	}
	b, _ := json.Marshal(req)
	return b
}

// TestUpdateQuestionHandler_NotFound 验证 PUT /api/v1/questions/{id} 在题目不存在时
// 返回 404 和“题目不存在”提示，且不触发 panic。
func TestUpdateQuestionHandler_NotFound(t *testing.T) {
	h := newTestQuestionHandler(t)

	defer func() {
		if r := recover(); r != nil {
			t.Fatalf("处理器不应 panic: %v", r)
		}
	}()

	req := httptest.NewRequest(http.MethodPut, "/api/v1/questions/not-exist-id", bytes.NewReader(validQuestionReqJSON()))
	req.SetPathValue("id", "not-exist-id")
	rec := httptest.NewRecorder()

	h.Update(rec, req)

	if rec.Code != http.StatusNotFound {
		t.Fatalf("期望 HTTP 404，实际: %d", rec.Code)
	}

	var resp map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil {
		t.Fatalf("解析响应体失败: %v", err)
	}
	if msg, _ := resp["message"].(string); msg != service.ErrQuestionNotFound.Error() {
		t.Fatalf("期望消息 '题目不存在'，实际: %v", resp["message"])
	}
}
