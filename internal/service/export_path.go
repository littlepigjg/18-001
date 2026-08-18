package service

import (
	"errors"
	"path/filepath"
	"strings"
)

// validateExportFile 校验导出文件名是否合法，避免读取 dataDir 之外的文件。
// 通过将文件名拼接到 dataDir 后计算相对路径，拒绝任何会逃逸 dataDir 的路径（绝对路径、../ 穿越等）。
func (s *ExportService) validateExportFile(fileName string) error {
	if fileName == "" {
		return errors.New("文件名不能为空")
	}
	if filepath.IsAbs(fileName) {
		return errors.New("不允许使用绝对路径")
	}

	base := filepath.Clean(s.dataDir)
	target := filepath.Clean(filepath.Join(base, fileName))
	rel, err := filepath.Rel(base, target)
	if err != nil {
		return errors.New("文件名不合法")
	}
	if rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
		return errors.New("不允许访问 data 目录之外的文件")
	}
	return nil
}
