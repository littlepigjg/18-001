package model

// Statistics 成绩统计结果。
type Statistics struct {
	TotalExams   int           `json:"total_exams"`
	AverageScore float64       `json:"average_score"`
	HighestScore int           `json:"highest_score"`
	LowestScore  int           `json:"lowest_score"`
	PassCount    int           `json:"pass_count"`
	PassRate     float64       `json:"pass_rate"` // 及格率（百分比）
	Distribution []ScoreBucket `json:"distribution"`
}

// ScoreBucket 分数分布区间统计。
type ScoreBucket struct {
	Range string `json:"range"`
	Count int    `json:"count"`
}
