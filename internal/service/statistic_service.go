package service

import (
	"exam-system/internal/model"
	"exam-system/internal/store"
)

// PassScore 及格分数线（百分制 60 分）。
const PassScore = 60

// StatisticService 成绩统计业务逻辑。
type StatisticService struct {
	store *store.Store
}

// NewStatisticService 创建统计服务。
func NewStatisticService(st *store.Store) *StatisticService {
	return &StatisticService{store: st}
}

// GetStatistics 计算全部已判分考试的成绩统计。
func (s *StatisticService) GetStatistics() *model.Statistics {
	exams := s.store.Exam.List()
	graded := make([]*model.Exam, 0)
	for _, e := range exams {
		if e.Status == model.ExamGraded {
			graded = append(graded, e)
		}
	}

	stat := &model.Statistics{
		TotalExams:   len(graded),
		Distribution: make([]model.ScoreBucket, 0),
	}

	// 无已判分考试时返回零值统计，避免除零产生 NaN 导致 JSON 编码失败
	// 进而在响应头已写出后写出空响应体。
	if len(graded) == 0 {
		stat.AverageScore = 0
		stat.HighestScore = 0
		stat.LowestScore = 0
		stat.PassCount = 0
		stat.PassRate = 0
		stat.Distribution = buildDistribution(graded)
		return stat
	}

	total := 0
	highest := -1
	lowest := -1
	passCount := 0
	for _, e := range graded {
		total += e.Score
		if highest == -1 || e.Score > highest {
			highest = e.Score
		}
		if lowest == -1 || e.Score < lowest {
			lowest = e.Score
		}
		// 及格线按总分折算
		threshold := e.TotalScore * PassScore / 100
		if e.Score >= threshold {
			passCount++
		}
	}

	count := len(graded)
	stat.AverageScore = float64(total) / float64(count)
	stat.HighestScore = highest
	stat.LowestScore = lowest
	stat.PassCount = passCount
	stat.PassRate = float64(passCount) / float64(count) * 100
	stat.Distribution = buildDistribution(graded)
	return stat
}

// buildDistribution 按得分率将考试划分到分数区间。
func buildDistribution(exams []*model.Exam) []model.ScoreBucket {
	buckets := []model.ScoreBucket{
		{Range: "0-20%", Count: 0},
		{Range: "20-40%", Count: 0},
		{Range: "40-60%", Count: 0},
		{Range: "60-80%", Count: 0},
		{Range: "80-100%", Count: 0},
	}
	for _, e := range exams {
		rate := 0
		if e.TotalScore > 0 {
			rate = e.Score * 100 / e.TotalScore
		}
		switch {
		case rate < 20:
			buckets[0].Count++
		case rate < 40:
			buckets[1].Count++
		case rate < 60:
			buckets[2].Count++
		case rate < 80:
			buckets[3].Count++
		default:
			buckets[4].Count++
		}
	}
	return buckets
}
