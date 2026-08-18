package model

// RegisterRequest 注册请求。
type RegisterRequest struct {
	Username string `json:"username"`
	Password string `json:"password"`
	Name     string `json:"name"`
	Role     string `json:"role"`
}

// LoginRequest 登录请求。
type LoginRequest struct {
	Username string `json:"username"`
	Password string `json:"password"`
}

// LoginResponse 登录响应。
type LoginResponse struct {
	Token string `json:"token"`
	User  *User  `json:"user"`
}

// CreateQuestionRequest 创建/更新题目请求。
type CreateQuestionRequest struct {
	Type       QuestionType `json:"type"`
	Content    string       `json:"content"`
	Options    []string     `json:"options"`
	Answer     []string     `json:"answer"`
	Score      int          `json:"score"`
	Difficulty int          `json:"difficulty"`
	Category   string       `json:"category"`
	Tags       []string     `json:"tags"`
}

// CreatePaperRequest 手工组卷请求。
type CreatePaperRequest struct {
	Title       string   `json:"title"`
	Description string   `json:"description"`
	QuestionIDs []string `json:"question_ids"`
	Duration    int      `json:"duration"`
}

// AutoPaperRequest 自动组卷请求。
type AutoPaperRequest struct {
	Title      string `json:"title"`
	Category   string `json:"category"`
	Difficulty int    `json:"difficulty"`
	Count      int    `json:"count"`
	Duration   int    `json:"duration"`
}

// SubmitExamRequest 提交考试请求。
type SubmitExamRequest struct {
	Answers []AnswerItem `json:"answers"`
}
