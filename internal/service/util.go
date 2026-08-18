package service

import (
	"crypto/rand"
	"fmt"
)

// newID 生成带前缀的唯一 ID，用于实体主键。
func newID(prefix string) string {
	b := make([]byte, 8)
	_, _ = rand.Read(b)
	return fmt.Sprintf("%s-%x", prefix, b)
}
