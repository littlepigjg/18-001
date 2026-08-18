// Package model 定义业务数据模型。
package model

import "time"

// QuestionType 题目类型。
type QuestionType string

const (
	// QuestionSingle 单选题
	QuestionSingle QuestionType = "single"
	// QuestionMultiple 多选题
	QuestionMultiple QuestionType = "multiple"
	// QuestionJudge 判断题
	QuestionJudge QuestionType = "judge"
)

// ValidQuestionTypes 合法题目类型集合，用于参数校验。
var ValidQuestionTypes = map[QuestionType]bool{
	QuestionSingle:   true,
	QuestionMultiple: true,
	QuestionJudge:    true,
}

// Question 题目实体，对应题库中的一道题目。
type Question struct {
	ID         string       `json:"id"`
	Type       QuestionType `json:"type"`
	Content    string       `json:"content"`
	Options    []string     `json:"options"`    // 选项列表，判断题可省略
	Answer     []string     `json:"answer"`     // 正确答案，单选/判断为单个元素，多选为多个元素
	Score      int          `json:"score"`      // 分值
	Difficulty int          `json:"difficulty"` // 难度 1-5
	Category   string       `json:"category"`   // 分类
	Tags       []string     `json:"tags"`       // 标签
	CreatedAt  int64        `json:"created_at"` // 创建时间（Unix 秒）
	UpdatedAt  int64        `json:"updated_at"` // 更新时间（Unix 秒）
}

// Now 返回当前 Unix 秒时间戳。
func Now() int64 {
	return time.Now().Unix()
}
