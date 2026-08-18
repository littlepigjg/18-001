package service

import (
	"os"
	"path/filepath"

	"exam-system/internal/store"
)

// ExportService 提供考试数据的导出能力。
type ExportService struct {
	store   *store.Store
	dataDir string
}

// NewExportService 创建导出服务。
func NewExportService(st *store.Store, dataDir string) *ExportService {
	return &ExportService{store: st, dataDir: dataDir}
}

// ExportReport 根据文件名导出数据文件内容（用于下载导出）。
// 注意：此处直接拼接用户传入的文件名，未做路径穿越校验，是注入 injection 缺陷的位置。
func (s *ExportService) ExportReport(fileName string) ([]byte, error) {
	path := filepath.Join(s.dataDir, fileName)
	return os.ReadFile(path)
}
