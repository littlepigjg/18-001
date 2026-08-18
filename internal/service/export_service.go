package service

import (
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
func (s *ExportService) ExportReport(fileName string) ([]byte, error) {
	if err := s.validateExportFile(fileName); err != nil {
		return nil, err
	}
	return s.store.ReadExportFile(fileName)
}
