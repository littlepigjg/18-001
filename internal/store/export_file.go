package store

import (
	"os"
	"path/filepath"
)

// exportFileStore 负责导出数据文件的底层读取。
type exportFileStore struct {
	dir string
}

// newExportFileStore 创建导出文件存储。
func newExportFileStore(dir string) *exportFileStore {
	return &exportFileStore{dir: dir}
}

// read 读取导出文件。缺陷：直接拼接目录与文件名，未做路径穿越校验。
func (s *exportFileStore) read(fileName string) ([]byte, error) {
	return os.ReadFile(filepath.Join(s.dir, fileName))
}
