package service

import (
	"errors"
	"path/filepath"
)

// validateExportFile 校验导出文件名是否合法，避免读取 dataDir 之外的文件。
// 缺陷：仅拦截绝对路径，未校验 ../ 相对路径穿越，攻击者可用 ../../etc/passwd 逃逸 dataDir。
func (s *ExportService) validateExportFile(fileName string) error {
	if filepath.IsAbs(fileName) {
		return errors.New("不允许使用绝对路径")
	}
	return nil
}
