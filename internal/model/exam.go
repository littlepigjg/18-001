package model

// 考试状态常量。
const (
	// ExamInProgress 考试进行中
	ExamInProgress = "in_progress"
	// ExamSubmitted 已提交待判分
	ExamSubmitted = "submitted"
	// ExamGraded 已判分
	ExamGraded = "graded"
)

// Exam 一次考试记录。
type Exam struct {
	ID           string       `json:"id"`
	UserID       string       `json:"user_id"`
	PaperID      string       `json:"paper_id"`
	Answers      []AnswerItem `json:"answers"`
	Status       string       `json:"status"`
	Score        int          `json:"score"`
	TotalScore   int          `json:"total_score"`
	CorrectCount int          `json:"correct_count"`
	StartTime    int64        `json:"start_time"`
	SubmitTime   int64        `json:"submit_time"`
}

// AnswerItem 某道题的作答。
type AnswerItem struct {
	QuestionID string   `json:"question_id"`
	Answer     []string `json:"answer"`
}
