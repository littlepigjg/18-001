package model

// 试卷状态常量。
const (
	// PaperDraft 草稿
	PaperDraft = "draft"
	// PaperPublished 已发布
	PaperPublished = "published"
)

// Paper 试卷实体。
type Paper struct {
	ID          string      `json:"id"`
	Title       string      `json:"title"`
	Description string      `json:"description"`
	Questions   []PaperItem `json:"questions"`
	TotalScore  int         `json:"total_score"`
	Duration    int         `json:"duration"` // 考试时长（分钟）
	Creator     string      `json:"creator"`
	Status      string      `json:"status"` // draft / published
	CreatedAt   int64       `json:"created_at"`
}

// PaperItem 试卷中的一道题目条目。
type PaperItem struct {
	QuestionID string `json:"question_id"`
	Score      int    `json:"score"`
}
