package store

import (
	"errors"
	"sort"
	"sync"

	"exam-system/internal/model"
)

// ErrPaperNotFound 试卷不存在。
var ErrPaperNotFound = errors.New("试卷不存在")

const paperFile = "papers.json"

// PaperStore 试卷存储，基于内存 map + JSON 文件持久化。
type PaperStore struct {
	mu     sync.RWMutex
	papers map[string]*model.Paper
	file   *jsonFileStore
}

// newPaperStore 创建试卷存储并加载持久化数据。
func newPaperStore(file *jsonFileStore) (*PaperStore, error) {
	s := &PaperStore{
		papers: make(map[string]*model.Paper),
		file:   file,
	}
	var list []*model.Paper
	if err := file.load(paperFile, &list); err != nil {
		return nil, err
	}
	for _, p := range list {
		s.papers[p.ID] = p
	}
	return s, nil
}

// List 返回全部试卷，按创建时间倒序排列。
func (s *PaperStore) List() []*model.Paper {
	s.mu.RLock()
	defer s.mu.RUnlock()
	list := make([]*model.Paper, 0, len(s.papers))
	for _, p := range s.papers {
		list = append(list, p)
	}
	sort.Slice(list, func(i, j int) bool {
		return list[i].CreatedAt > list[j].CreatedAt
	})
	return list
}

// Get 按 ID 返回试卷。
func (s *PaperStore) Get(id string) (*model.Paper, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	p, ok := s.papers[id]
	return p, ok
}

// Create 新增试卷。
func (s *PaperStore) Create(p *model.Paper) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.papers[p.ID] = p
	return s.persistLocked()
}

// Update 更新试卷。
func (s *PaperStore) Update(p *model.Paper) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.papers[p.ID]; !ok {
		return ErrPaperNotFound
	}
	s.papers[p.ID] = p
	return s.persistLocked()
}

// Delete 删除试卷。
func (s *PaperStore) Delete(id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.papers[id]; !ok {
		return ErrPaperNotFound
	}
	delete(s.papers, id)
	return s.persistLocked()
}

// persistLocked 将内存数据写入 JSON 文件，调用方需持有写锁。
func (s *PaperStore) persistLocked() error {
	list := make([]*model.Paper, 0, len(s.papers))
	for _, p := range s.papers {
		list = append(list, p)
	}
	_, err := s.file.save(paperFile, list)
	return err
}
