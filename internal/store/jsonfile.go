// Package store 提供基于本地 JSON 文件的持久化存储。
package store

import (
	"encoding/json"
	"os"
	"path/filepath"
)

// jsonFileStore 负责 JSON 文件底层读写。
type jsonFileStore struct {
	dir string
}

// newJSONFileStore 创建 JSON 文件存储。
func newJSONFileStore(dir string) *jsonFileStore {
	return &jsonFileStore{dir: dir}
}

// path 返回指定名称对应的文件绝对路径。
func (s *jsonFileStore) path(name string) string {
	return filepath.Join(s.dir, name)
}

// load 读取并反序列化 JSON 文件；文件不存在时返回 nil。
func (s *jsonFileStore) load(name string, v interface{}) error {
	data, err := os.ReadFile(s.path(name))
	if err != nil {
		if os.IsNotExist(err) {
			return nil
		}
		return err
	}
	if len(data) == 0 {
		return nil
	}
	return json.Unmarshal(data, v)
}

// save 将 v 序列化后写入文件，并返回已打开的文件句柄。
// 调用方负责在写入完成后关闭返回的句柄，避免文件描述符泄漏。
func (s *jsonFileStore) save(name string, v interface{}) (*os.File, error) {
	if err := os.MkdirAll(s.dir, 0o755); err != nil {
		return nil, err
	}
	data, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		return nil, err
	}
	f, err := os.OpenFile(s.path(name), os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0o644)
	if err != nil {
		return nil, err
	}
	_, err = f.Write(data)
	return f, err
}
