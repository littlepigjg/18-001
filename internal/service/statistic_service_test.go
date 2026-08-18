package service

import (
	"encoding/json"
	"math"
	"testing"

	"exam-system/internal/model"
	"exam-system/internal/store"
)

// newTestStore 返回使用临时数据目录的存储实例，并清理其状态。
func newTestStore(t *testing.T) *store.Store {
	t.Helper()
	dir := t.TempDir()
	st, err := store.New(dir)
	if err != nil {
		t.Fatalf("store.New: %v", err)
	}
	return st
}

// TestGetStatistics_NoGradedExams 验证在没有任何已判分考试时，
// 统计结果返回有效的零值（而非 NaN），能够被正常 JSON 序列化。
// 回归场景：清空全部已判分考试后 GET /api/v1/statistics 返回 HTTP 200 + 0 字节空响应体。
func TestGetStatistics_NoGradedExams(t *testing.T) {
	st := newTestStore(t)
	svc := NewStatisticService(st)

	stat := svc.GetStatistics()

	if stat == nil {
		t.Fatal("GetStatistics returned nil statistics")
	}
	if stat.TotalExams != 0 {
		t.Fatalf("TotalExams = %d, want 0", stat.TotalExams)
	}

	// 核心断言：所有数值字段不得为 NaN/Inf，否则下游 JSON 编码会失败。
	if math.IsNaN(stat.AverageScore) || math.IsInf(stat.AverageScore, 0) {
		t.Fatalf("AverageScore is NaN/Inf: %v", stat.AverageScore)
	}
	if math.IsNaN(stat.PassRate) || math.IsInf(stat.PassRate, 0) {
		t.Fatalf("PassRate is NaN/Inf: %v", stat.PassRate)
	}

	// 期望值为 0（符合需求：total_exams/average_score/pass_rate 均为 0）。
	if stat.AverageScore != 0 {
		t.Fatalf("AverageScore = %v, want 0", stat.AverageScore)
	}
	if stat.PassRate != 0 {
		t.Fatalf("PassRate = %v, want 0", stat.PassRate)
	}
	if stat.HighestScore != 0 {
		t.Fatalf("HighestScore = %d, want 0", stat.HighestScore)
	}
	if stat.LowestScore != 0 {
		t.Fatalf("LowestScore = %d, want 0", stat.LowestScore)
	}
	if stat.PassCount != 0 {
		t.Fatalf("PassCount = %d, want 0", stat.PassCount)
	}

	// 必须可被 JSON 序列化为非空、合法的 JSON（原 bug 在此失败）。
	data, err := json.Marshal(stat)
	if err != nil {
		t.Fatalf("marshal statistics: %v", err)
	}
	if len(data) == 0 {
		t.Fatal("serialized statistics is empty")
	}
}

// TestGetStatistics_WithGradedExams 验证存在已判分考试时统计计算正确，
// 确保零值快路径不会破坏正常路径。
func TestGetStatistics_WithGradedExams(t *testing.T) {
	st := newTestStore(t)
	// 1 场满分（100），1 场不及格（30，满分100），1 场未判分（不计入）。
	graded := []*model.Exam{
		{ID: "e1", UserID: "u1", PaperID: "p1", Status: model.ExamGraded, Score: 100, TotalScore: 100, StartTime: 3},
		{ID: "e2", UserID: "u2", PaperID: "p1", Status: model.ExamGraded, Score: 30, TotalScore: 100, StartTime: 2},
		{ID: "e3", UserID: "u3", PaperID: "p1", Status: model.ExamSubmitted, Score: 0, TotalScore: 100, StartTime: 1},
	}
	for _, e := range graded {
		if err := st.Exam.Create(e); err != nil {
			t.Fatalf("create exam %s: %v", e.ID, err)
		}
	}

	svc := NewStatisticService(st)
	stat := svc.GetStatistics()

	if stat.TotalExams != 2 {
		t.Fatalf("TotalExams = %d, want 2", stat.TotalExams)
	}
	// (100 + 30) / 2 = 65
	if stat.AverageScore != 65 {
		t.Fatalf("AverageScore = %v, want 65", stat.AverageScore)
	}
	if stat.HighestScore != 100 {
		t.Fatalf("HighestScore = %d, want 100", stat.HighestScore)
	}
	if stat.LowestScore != 30 {
		t.Fatalf("LowestScore = %d, want 30", stat.LowestScore)
	}
	// 及格线 = 100 * 60 / 100 = 60；仅 e1(100>=60) 通过 => 1/2=50%
	if stat.PassCount != 1 {
		t.Fatalf("PassCount = %d, want 1", stat.PassCount)
	}
	if stat.PassRate != 50 {
		t.Fatalf("PassRate = %v, want 50", stat.PassRate)
	}
}
