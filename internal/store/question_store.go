package store

import (
	"errors"
	"sort"
	"sync"

	"exam-system/internal/model"
)

// ErrQuestionNotFound 题目不存在。
var ErrQuestionNotFound = errors.New("题目不存在")

const questionFile = "questions.json"

// QuestionStore 题库存储，基于内存 map + JSON 文件持久化。
type QuestionStore struct {
	mu        sync.RWMutex
	questions map[string]*model.Question
	file      *jsonFileStore
}

// newQuestionStore 创建题库存储并加载持久化数据。
func newQuestionStore(file *jsonFileStore) (*QuestionStore, error) {
	s := &QuestionStore{
		questions: make(map[string]*model.Question),
		file:      file,
	}
	var list []*model.Question
	if err := file.load(questionFile, &list); err != nil {
		return nil, err
	}
	for _, q := range list {
		s.questions[q.ID] = q
	}
	return s, nil
}

// List 返回全部题目，按创建时间倒序排列。
func (s *QuestionStore) List() []*model.Question {
	s.mu.RLock()
	defer s.mu.RUnlock()
	list := make([]*model.Question, 0, len(s.questions))
	for _, q := range s.questions {
		list = append(list, q)
	}
	sort.Slice(list, func(i, j int) bool {
		return list[i].CreatedAt > list[j].CreatedAt
	})
	return list
}

// Get 按 ID 返回题目。
func (s *QuestionStore) Get(id string) (*model.Question, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	q, ok := s.questions[id]
	return q, ok
}

// GetByIDs 按 ID 列表返回题目，保持入参顺序。
func (s *QuestionStore) GetByIDs(ids []string) []*model.Question {
	s.mu.RLock()
	defer s.mu.RUnlock()
	result := make([]*model.Question, 0, len(ids))
	for _, id := range ids {
		if q, ok := s.questions[id]; ok {
			result = append(result, q)
		}
	}
	return result
}

// Create 新增题目。
func (s *QuestionStore) Create(q *model.Question) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.questions[q.ID] = q
	return s.persistLocked()
}

// Update 更新题目。
func (s *QuestionStore) Update(q *model.Question) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.questions[q.ID]; !ok {
		return ErrQuestionNotFound
	}
	s.questions[q.ID] = q
	return s.persistLocked()
}

// Delete 删除题目。
func (s *QuestionStore) Delete(id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.questions[id]; !ok {
		return ErrQuestionNotFound
	}
	delete(s.questions, id)
	return s.persistLocked()
}

// Count 返回题目总数。
func (s *QuestionStore) Count() int {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return len(s.questions)
}

// persistLocked 将内存数据写入 JSON 文件，调用方需持有写锁。
func (s *QuestionStore) persistLocked() error {
	list := make([]*model.Question, 0, len(s.questions))
	for _, q := range s.questions {
		list = append(list, q)
	}
	_, err := s.file.save(questionFile, list)
	return err
}
