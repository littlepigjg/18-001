package response

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

// TestWrite_EncodeFailureReturns500 验证当响应体无法被 JSON 序列化（如含 NaN）时，
// 返回 HTTP 500 而非已提交状态码 + 空响应体。
// 回归场景：原实现先 WriteHeader 再 Encoder.Encode 直接写 ResponseWriter，
// 编码失败时头部已提交，调用方吞掉错误，最终返回 HTTP 200 + 0 字节。
func TestWrite_EncodeFailureReturns500(t *testing.T) {
	// 运行时除零产生 NaN（常量 0/0 在编译期即被拒绝，故从变量派生）。
	zero := 0.0
	nan := struct {
		V float64 `json:"v"`
	}{
		V: zero / zero,
	}

	rec := httptest.NewRecorder()
	write(rec, http.StatusOK, &Response{Code: 0, Message: "success", Data: nan})

	if rec.Code != http.StatusInternalServerError {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusInternalServerError)
	}
	if rec.Body.Len() == 0 {
		t.Fatal("response body is empty; expected JSON error payload")
	}
	var got Response
	if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
		t.Fatalf("unmarshal error body: %v (body=%q)", err, rec.Body.String())
	}
	if got.Code != 500 {
		t.Fatalf("error code = %d, want 500", got.Code)
	}
}

// TestSuccess_ReturnsValidJSON 验证正常响应路径：HTTP 200 且响应体为合法 JSON，
// 防止重写 write 时破坏正常路径。
func TestSuccess_ReturnsValidJSON(t *testing.T) {
	rec := httptest.NewRecorder()
	Success(rec, map[string]int{"total_exams": 0, "average_score": 0})

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusOK)
	}
	if rec.Body.Len() == 0 {
		t.Fatal("response body is empty")
	}
	var got Response
	if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
		t.Fatalf("unmarshal: %v (body=%q)", err, rec.Body.String())
	}
	if got.Code != 0 {
		t.Fatalf("code = %d, want 0", got.Code)
	}
	if got.Message != "success" {
		t.Fatalf("message = %q, want success", got.Message)
	}
}
