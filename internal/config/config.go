// Package config 提供应用配置的加载能力。
package config

import (
	"os"
	"time"
)

// Config 应用配置。
type Config struct {
	Port     string        // 服务监听端口
	DataDir  string        // 本地 JSON 数据目录
	Secret   string        // 令牌签名密钥
	TokenTTL time.Duration // 令牌有效期
}

// Load 从环境变量加载配置，未设置时使用默认值。
func Load() *Config {
	return &Config{
		Port:     getEnv("PORT", "8080"),
		DataDir:  getEnv("DATA_DIR", "./data"),
		Secret:   getEnv("AUTH_SECRET", "exam-system-secret"),
		TokenTTL: 24 * time.Hour,
	}
}

// getEnv 读取环境变量，为空时返回默认值。
func getEnv(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}
