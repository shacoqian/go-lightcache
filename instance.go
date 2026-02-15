package lightcache

import (
	"sync"

	"github.com/shacoqian/go-lightcache/cache"
)

var (
	instance cache.ICache
	once     sync.Once
	mu       sync.RWMutex
)

// Instance 获取全局单例 Cache 实例
// 使用默认配置：默认过期时间 5 分钟，清理间隔 10 分钟
// 默认使用内存缓存，可通过 SetInstance 替换为 Redis
func GetLightCache() cache.ICache {
	once.Do(func() {
		instance = NewDefault()
	})
	mu.RLock()
	defer mu.RUnlock()
	return instance
}

// SetLightCache 设置全局单例（用于测试或替换实现）
//
// 注意：应该在程序初始化时调用，避免并发调用
func SetLightCache(c cache.ICache) {
	once.Do(func() {}) // 确保后续 GetLightCache 不会再覆盖
	mu.Lock()
	instance = c
	mu.Unlock()
}

// Reset 重置全局单例（主要用于测试）
//
// 注意：此方法不是线程安全的
func Reset() {
	if instance != nil {
		instance.Close()
	}
	instance = nil
	once = sync.Once{}
}
