package store

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
)

// exportFileStore 负责导出数据文件的底层读取。
type exportFileStore struct {
	dir string
}

// newExportFileStore 创建导出文件存储。
func newExportFileStore(dir string) *exportFileStore {
	return &exportFileStore{dir: dir}
}

// read 读取导出文件，并做二次边界校验，确保只读取 dir 目录内的文件。
func (s *exportFileStore) read(fileName string) ([]byte, error) {
	base := filepath.Clean(s.dir)
	target := filepath.Clean(filepath.Join(base, fileName))
	rel, err := filepath.Rel(base, target)
	if err != nil {
		return nil, errors.New("文件名不合法")
	}
	if rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
		return nil, errors.New("不允许访问 data 目录之外的文件")
	}
	return os.ReadFile(target)
}
