package store

import (
	"errors"
	"sync"

	"exam-system/internal/model"
)

// ErrUserNotFound 用户不存在。
var ErrUserNotFound = errors.New("用户不存在")

// ErrUserExists 用户名已存在。
var ErrUserExists = errors.New("用户名已存在")

const userFile = "users.json"

// UserStore 用户存储，基于内存 map + JSON 文件持久化。
type UserStore struct {
	mu    sync.RWMutex
	users map[string]*model.User
	file  *jsonFileStore
}

// newUserStore 创建用户存储并加载持久化数据。
func newUserStore(file *jsonFileStore) (*UserStore, error) {
	s := &UserStore{
		users: make(map[string]*model.User),
		file:  file,
	}
	var list []*model.User
	if err := file.load(userFile, &list); err != nil {
		return nil, err
	}
	for _, u := range list {
		s.users[u.ID] = u
	}
	return s, nil
}

// Get 按 ID 返回用户。
func (s *UserStore) Get(id string) (*model.User, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	u, ok := s.users[id]
	return u, ok
}

// GetByUsername 按用户名返回用户。
func (s *UserStore) GetByUsername(username string) (*model.User, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	for _, u := range s.users {
		if u.Username == username {
			return u, true
		}
	}
	return nil, false
}

// Create 新增用户。
func (s *UserStore) Create(u *model.User) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.users[u.ID] = u
	return s.persistLocked()
}

// persistLocked 将内存数据写入 JSON 文件，调用方需持有写锁。
func (s *UserStore) persistLocked() error {
	list := make([]*model.User, 0, len(s.users))
	for _, u := range s.users {
		list = append(list, u)
	}
	_, err := s.file.save(userFile, list)
	return err
}
