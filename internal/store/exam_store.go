package store

import (
	"errors"
	"sort"
	"sync"

	"exam-system/internal/model"
)

// ErrExamNotFound 考试记录不存在。
var ErrExamNotFound = errors.New("考试记录不存在")

const examFile = "exams.json"

// ExamStore 考试记录存储，基于内存 map + JSON 文件持久化。
type ExamStore struct {
	mu    sync.RWMutex
	exams map[string]*model.Exam
	file  *jsonFileStore
}

// newExamStore 创建考试存储并加载持久化数据。
func newExamStore(file *jsonFileStore) (*ExamStore, error) {
	s := &ExamStore{
		exams: make(map[string]*model.Exam),
		file:  file,
	}
	var list []*model.Exam
	if err := file.load(examFile, &list); err != nil {
		return nil, err
	}
	for _, e := range list {
		s.exams[e.ID] = e
	}
	return s, nil
}

// List 返回全部考试记录，按开始时间倒序排列。
func (s *ExamStore) List() []*model.Exam {
	s.mu.RLock()
	defer s.mu.RUnlock()
	list := make([]*model.Exam, 0, len(s.exams))
	for _, e := range s.exams {
		list = append(list, e)
	}
	sort.Slice(list, func(i, j int) bool {
		return list[i].StartTime > list[j].StartTime
	})
	return list
}

// Get 按 ID 返回考试记录。
func (s *ExamStore) Get(id string) (*model.Exam, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	e, ok := s.exams[id]
	return e, ok
}

// ListByUser 返回某用户的全部考试记录，按开始时间倒序排列。
func (s *ExamStore) ListByUser(userID string) []*model.Exam {
	s.mu.RLock()
	defer s.mu.RUnlock()
	list := make([]*model.Exam, 0)
	for _, e := range s.exams {
		if e.UserID == userID {
			list = append(list, e)
		}
	}
	sort.Slice(list, func(i, j int) bool {
		return list[i].StartTime > list[j].StartTime
	})
	return list
}

// Create 新增考试记录。
func (s *ExamStore) Create(e *model.Exam) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.exams[e.ID] = e
	return s.persistLocked()
}

// Save 保存（更新）考试记录，提交判分后使用。
func (s *ExamStore) Save(e *model.Exam) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.exams[e.ID] = e
	return s.persistLocked()
}

// persistLocked 将内存数据写入 JSON 文件，调用方需持有写锁。
func (s *ExamStore) persistLocked() error {
	list := make([]*model.Exam, 0, len(s.exams))
	for _, e := range s.exams {
		list = append(list, e)
	}
	_, err := s.file.save(examFile, list)
	return err
}
