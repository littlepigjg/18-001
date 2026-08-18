package service

import (
	"errors"
	"strings"
	"time"

	"exam-system/internal/model"
	"exam-system/internal/store"
)

var (
	// ErrQuestionNotFound 题目不存在。
	ErrQuestionNotFound = errors.New("题目不存在")
	// ErrInvalidQuestion 题目参数不合法。
	ErrInvalidQuestion = errors.New("题目参数不合法")
)

// QuestionService 题库管理业务逻辑。
type QuestionService struct {
	store *store.Store
}

// NewQuestionService 创建题库服务。
func NewQuestionService(st *store.Store) *QuestionService {
	return &QuestionService{store: st}
}

// CreateQuestion 创建题目。
func (s *QuestionService) CreateQuestion(req *model.CreateQuestionRequest) (*model.Question, error) {
	now := time.Now().Unix()
	q := &model.Question{
		ID:         newID("q"),
		Type:       req.Type,
		Content:    strings.TrimSpace(req.Content),
		Options:    req.Options,
		Answer:     req.Answer,
		Score:      req.Score,
		Difficulty: req.Difficulty,
		Category:   req.Category,
		Tags:       req.Tags,
		CreatedAt:  now,
		UpdatedAt:  now,
	}
	if err := validateQuestion(q); err != nil {
		return nil, err
	}
	if err := s.store.Question.Create(q); err != nil {
		return nil, err
	}
	return q, nil
}

// UpdateQuestion 更新题目。
func (s *QuestionService) UpdateQuestion(id string, req *model.CreateQuestionRequest) (*model.Question, error) {
	q, ok := s.store.Question.Get(id)
	if !ok {
		return nil, ErrQuestionNotFound
	}
	q.Type = req.Type
	q.Content = strings.TrimSpace(req.Content)
	q.Options = req.Options
	q.Answer = req.Answer
	q.Score = req.Score
	q.Difficulty = req.Difficulty
	q.Category = req.Category
	q.Tags = req.Tags
	q.UpdatedAt = time.Now().Unix()
	if err := validateQuestion(q); err != nil {
		return nil, err
	}
	if err := s.store.Question.Update(q); err != nil {
		return nil, err
	}
	return q, nil
}

// DeleteQuestion 删除题目。
func (s *QuestionService) DeleteQuestion(id string) error {
	if err := s.store.Question.Delete(id); err != nil {
		return err
	}
	return nil
}

// GetQuestion 获取单个题目。
func (s *QuestionService) GetQuestion(id string) (*model.Question, error) {
	q, ok := s.store.Question.Get(id)
	if !ok {
		return nil, ErrQuestionNotFound
	}
	return q, nil
}

// ListQuestions 按分类/关键字过滤题目。
func (s *QuestionService) ListQuestions(category, keyword string) ([]*model.Question, error) {
	list := s.store.Question.List()
	if category == "" && keyword == "" {
		return list, nil
	}
	result := make([]*model.Question, 0)
	for _, q := range list {
		if category != "" && q.Category != category {
			continue
		}
		if keyword != "" && !strings.Contains(q.Content, keyword) {
			continue
		}
		result = append(result, q)
	}
	return result, nil
}

// validateQuestion 校验题目字段合法性。
func validateQuestion(q *model.Question) error {
	if !model.ValidQuestionTypes[q.Type] {
		return ErrInvalidQuestion
	}
	if q.Content == "" {
		return errors.New("题目内容不能为空")
	}
	if q.Score <= 0 {
		return errors.New("分值必须大于 0")
	}
	if q.Difficulty < 1 || q.Difficulty > 5 {
		return errors.New("难度必须在 1-5 之间")
	}
	if len(q.Answer) == 0 {
		return errors.New("答案不能为空")
	}
	if q.Type != model.QuestionJudge && len(q.Options) < 2 {
		return errors.New("选择题至少需要 2 个选项")
	}
	if q.Type == model.QuestionJudge && len(q.Options) == 0 {
		q.Options = []string{"正确", "错误"}
	}
	for _, a := range q.Answer {
		found := false
		for _, o := range q.Options {
			if a == o {
				found = true
				break
			}
		}
		if !found {
			return errors.New("答案必须为选项之一")
		}
	}
	return nil
}
