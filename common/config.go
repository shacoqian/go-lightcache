package common

import "time"

// Config 缓存配置
type Config struct {
	// DefaultExpiration 默认过期时间（0 表示永不过期）
	DefaultExpiration time.Duration

	// CleanupInterval 清理过期条目的时间间隔
	CleanupInterval time.Duration
}

// DefaultConfig 返回默认配置
func DefaultConfig() Config {
	return Config{
		DefaultExpiration: 5 * time.Minute,
		CleanupInterval:   10 * time.Minute,
	}
}
