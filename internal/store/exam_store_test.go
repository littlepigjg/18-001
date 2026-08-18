package store

import (
	"fmt"
	"path/filepath"
	"sync"
	"testing"

	"exam-system/internal/model"
)

// TestExamStoreSaveConcurrent 验证并发提交判分时 ExamStore 不会因
// "concurrent map writes" 崩溃。修复前 Save 未加写锁，并发写入 s.exams
// 与 Get/List 的并发读取会触发 fatal error 导致进程退出。
func TestExamStoreSaveConcurrent(t *testing.T) {
	dir := t.TempDir()
	s, err := newExamStore(newJSONFileStore(filepath.Join(dir, "data")))
	if err != nil {
		t.Fatalf("newExamStore: %v", err)
	}

	// 预置若干份考试记录，并提前填好判分结果，避免在并发段内修改同一结构体字段。
	const n = 50
	exams := make([]*model.Exam, n)
	for i := range exams {
		e := &model.Exam{
			ID:        fmt.Sprintf("e%d", i),
			UserID:    "u1",
			Status:    model.ExamGraded,
			Score:     100,
			TotalScore: 100,
		}
		if err := s.Create(e); err != nil {
			t.Fatalf("Create: %v", err)
		}
		exams[i] = e
	}

	// 并发对每份考试调用 Save（判分后落库），并穿插 Get/ListByUser 读取，
	// 制造 map 读写竞争——即线上并发提交判分时的崩溃场景。
	var wg sync.WaitGroup
	for i := 0; i < n; i++ {
		wg.Add(2)
		go func(e *model.Exam) {
			defer wg.Done()
			if err := s.Save(e); err != nil {
				t.Errorf("Save: %v", err)
			}
		}(exams[i])
		go func(id string) {
			defer wg.Done()
			_, _ = s.Get(id)
			_ = s.ListByUser("u1")
		}(exams[i].ID)
	}
	wg.Wait()

	// 校验全部记录均已落库且判分结果正确。
	for _, e := range exams {
		got, ok := s.Get(e.ID)
		if !ok {
			t.Fatalf("Get(%s) not found", e.ID)
		}
		if got.Status != model.ExamGraded || got.Score != 100 {
			t.Fatalf("exam %s = %+v, want graded/100", e.ID, got)
		}
	}
}
