package service

import (
	"errors"
	"math/rand"
	"time"

	"exam-system/internal/model"
	"exam-system/internal/store"
)

var (
	// ErrPaperNotFound 试卷不存在。
	ErrPaperNotFound = errors.New("试卷不存在")
	// ErrNoQuestions 题库中没有符合条件的题目。
	ErrNoQuestions = errors.New("题库中没有符合条件的题目")
	// ErrQuestionMissing 部分题目不存在。
	ErrQuestionMissing = errors.New("部分题目不存在")
)

// PaperService 试卷管理与组卷业务逻辑。
type PaperService struct {
	store *store.Store
}

// NewPaperService 创建试卷服务。
func NewPaperService(st *store.Store) *PaperService {
	return &PaperService{store: st}
}

// CreatePaper 手工组卷。
func (s *PaperService) CreatePaper(creator string, req *model.CreatePaperRequest) (*model.Paper, error) {
	if req.Title == "" {
		return nil, errors.New("试卷标题不能为空")
	}
	if len(req.QuestionIDs) == 0 {
		return nil, errors.New("试卷至少需要一道题目")
	}
	questions := s.store.Question.GetByIDs(req.QuestionIDs)
	if len(questions) != len(req.QuestionIDs) {
		return nil, ErrQuestionMissing
	}
	paper := &model.Paper{
		ID:          newID("p"),
		Title:       req.Title,
		Description: req.Description,
		Duration:    req.Duration,
		Creator:     creator,
		Status:      model.PaperDraft,
		CreatedAt:   time.Now().Unix(),
	}
	for _, q := range questions {
		score := q.Score
		if score <= 0 {
			score = 1
		}
		paper.Questions = append(paper.Questions, model.PaperItem{QuestionID: q.ID, Score: score})
		paper.TotalScore += score
	}
	if err := s.store.Paper.Create(paper); err != nil {
		return nil, err
	}
	return paper, nil
}

// AutoGenerate 自动组卷：按分类/难度随机抽取指定数量的题目。
func (s *PaperService) AutoGenerate(creator string, req *model.AutoPaperRequest) (*model.Paper, error) {
	if req.Title == "" {
		return nil, errors.New("试卷标题不能为空")
	}
	pool := s.filterQuestions(req.Category, req.Difficulty)
	if len(pool) == 0 {
		return nil, ErrNoQuestions
	}
	if req.Count <= 0 {
		req.Count = len(pool)
	}
	// 当请求题数超过候选池大小时，按候选池大小截断，避免切片越界 panic
	if req.Count > len(pool) {
		req.Count = len(pool)
	}
	// 随机打乱候选题目顺序
	rand.Shuffle(len(pool), func(i, j int) {
		pool[i], pool[j] = pool[j], pool[i]
	})
	selected := pool[:req.Count]

	paper := &model.Paper{
		ID:          newID("p"),
		Title:       req.Title,
		Description: "自动组卷",
		Duration:    req.Duration,
		Creator:     creator,
		Status:      model.PaperDraft,
		CreatedAt:   time.Now().Unix(),
	}
	for _, q := range selected {
		score := q.Score
		if score <= 0 {
			score = 1
		}
		paper.Questions = append(paper.Questions, model.PaperItem{QuestionID: q.ID, Score: score})
		paper.TotalScore += score
	}
	if err := s.store.Paper.Create(paper); err != nil {
		return nil, err
	}
	return paper, nil
}

// filterQuestions 按分类/难度过滤题目。
func (s *PaperService) filterQuestions(category string, difficulty int) []*model.Question {
	all := s.store.Question.List()
	result := make([]*model.Question, 0)
	for _, q := range all {
		if category != "" && q.Category != category {
			continue
		}
		if difficulty > 0 && q.Difficulty != difficulty {
			continue
		}
		result = append(result, q)
	}
	return result
}

// GetPaper 获取试卷。
func (s *PaperService) GetPaper(id string) (*model.Paper, error) {
	p, ok := s.store.Paper.Get(id)
	if !ok {
		return nil, ErrPaperNotFound
	}
	return p, nil
}

// GetPaperQuestions 返回试卷包含的完整题目列表（按试卷顺序）。
func (s *PaperService) GetPaperQuestions(paperID string) ([]*model.Question, error) {
	p, ok := s.store.Paper.Get(paperID)
	if !ok {
		return nil, ErrPaperNotFound
	}
	ids := make([]string, 0, len(p.Questions))
	for _, item := range p.Questions {
		ids = append(ids, item.QuestionID)
	}
	return s.store.Question.GetByIDs(ids), nil
}

// ListPapers 返回全部试卷。
func (s *PaperService) ListPapers() []*model.Paper {
	return s.store.Paper.List()
}

// Publish 发布试卷。
func (s *PaperService) Publish(id string) (*model.Paper, error) {
	p, ok := s.store.Paper.Get(id)
	if !ok {
		return nil, ErrPaperNotFound
	}
	p.Status = model.PaperPublished
	if err := s.store.Paper.Update(p); err != nil {
		return nil, err
	}
	return p, nil
}

// Delete 删除试卷。
func (s *PaperService) Delete(id string) error {
	return s.store.Paper.Delete(id)
}
