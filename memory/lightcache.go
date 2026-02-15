package memory

import (
	"go-lightcache/cache"
	"go-lightcache/common"
	"sync"
	"time"

	gocache "github.com/patrickmn/go-cache"
)

// lightCache 是 Cache 接口的内存实现
// 使用 go-cache 存储所有数据（String 和 Hash）
// 使用 hashIndex 维护 Hash key 到 field 集合的索引，避免全量遍历
type lightCache struct {
	cache     *gocache.Cache
	hashIndex map[string]map[string]struct{} // key -> set of fields
	mu        sync.RWMutex                   // 保护 hashIndex
}

// New 创建一个新的内存 Cache 实例
func New(config common.Config) cache.ICache {
	return &lightCache{
		cache:     gocache.New(config.DefaultExpiration, config.CleanupInterval),
		hashIndex: make(map[string]map[string]struct{}),
	}
}

// NewDefault 使用默认配置创建实例
func NewDefault() cache.ICache {
	return New(common.DefaultConfig())
}

// ==================== String 类型操作 ====================

func (c *lightCache) Set(key string, value interface{}) error {
	c.cache.Set(key, value, gocache.NoExpiration)
	return nil
}

func (c *lightCache) SetEx(key string, value interface{}, seconds int) error {
	var duration time.Duration
	if seconds > 0 {
		duration = time.Duration(seconds) * time.Second
	} else {
		duration = gocache.NoExpiration
	}
	c.cache.Set(key, value, duration)
	return nil
}

func (c *lightCache) Get(key string) (interface{}, error) {
	value, found := c.cache.Get(key)
	if !found {
		return nil, common.ErrKeyNotFound
	}
	return value, nil
}

// ==================== Hash 类型操作 ====================

// hashKey 生成 Hash 字段的 cache key
// 使用 \x00 作为分隔符，避免 key 或 field 中含 ":" 导致冲突
func (c *lightCache) hashKey(key, field string) string {
	return "h\x00" + key + "\x00" + field
}

// addHashIndex 将 field 加入 hashIndex
func (c *lightCache) addHashIndex(key, field string) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.hashIndex[key] == nil {
		c.hashIndex[key] = make(map[string]struct{})
	}
	c.hashIndex[key][field] = struct{}{}
}

// removeHashIndex 从 hashIndex 中移除 field，如果 hash 为空则移除整个 key
func (c *lightCache) removeHashIndex(key, field string) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if fields, ok := c.hashIndex[key]; ok {
		delete(fields, field)
		if len(fields) == 0 {
			delete(c.hashIndex, key)
		}
	}
}

func (c *lightCache) HSet(key, field string, value interface{}) error {
	cacheKey := c.hashKey(key, field)
	c.cache.Set(cacheKey, value, gocache.NoExpiration)
	c.addHashIndex(key, field)
	return nil
}

func (c *lightCache) HSetEx(key, field string, value interface{}, seconds int) error {
	cacheKey := c.hashKey(key, field)

	var duration time.Duration
	if seconds > 0 {
		duration = time.Duration(seconds) * time.Second
	} else {
		duration = gocache.NoExpiration
	}

	c.cache.Set(cacheKey, value, duration)
	c.addHashIndex(key, field)
	return nil
}

func (c *lightCache) HGet(key, field string) (interface{}, error) {
	cacheKey := c.hashKey(key, field)

	value, found := c.cache.Get(cacheKey)
	if !found {
		// 条目可能已过期，清理索引
		c.removeHashIndex(key, field)
		return nil, common.ErrFieldNotFound
	}

	return value, nil
}

func (c *lightCache) HGetAll(key string) (map[string]interface{}, error) {
	c.mu.RLock()
	fields, ok := c.hashIndex[key]
	if !ok || len(fields) == 0 {
		c.mu.RUnlock()
		return nil, common.ErrKeyNotFound
	}
	// 复制 field 列表，避免持锁时间过长
	fieldList := make([]string, 0, len(fields))
	for f := range fields {
		fieldList = append(fieldList, f)
	}
	c.mu.RUnlock()

	result := make(map[string]interface{}, len(fieldList))
	var expired []string
	for _, field := range fieldList {
		cacheKey := c.hashKey(key, field)
		value, found := c.cache.Get(cacheKey)
		if found {
			result[field] = value
		} else {
			expired = append(expired, field)
		}
	}

	// 清理已过期的索引
	if len(expired) > 0 {
		c.mu.Lock()
		for _, field := range expired {
			if fields, ok := c.hashIndex[key]; ok {
				delete(fields, field)
				if len(fields) == 0 {
					delete(c.hashIndex, key)
				}
			}
		}
		c.mu.Unlock()
	}

	if len(result) == 0 {
		return nil, common.ErrKeyNotFound
	}

	return result, nil
}

func (c *lightCache) HDel(key string, fields ...string) (int, error) {
	if len(fields) == 0 {
		return 0, nil
	}

	deleted := 0
	c.mu.Lock()
	defer c.mu.Unlock()

	indexFields := c.hashIndex[key]
	for _, field := range fields {
		cacheKey := c.hashKey(key, field)
		if indexFields != nil {
			if _, exists := indexFields[field]; exists {
				c.cache.Delete(cacheKey)
				delete(indexFields, field)
				deleted++
			}
		}
	}

	if indexFields != nil && len(indexFields) == 0 {
		delete(c.hashIndex, key)
	}

	return deleted, nil
}

func (c *lightCache) HExists(key, field string) (bool, error) {
	cacheKey := c.hashKey(key, field)
	_, found := c.cache.Get(cacheKey)
	if !found {
		// 可能已过期，清理索引
		c.removeHashIndex(key, field)
	}
	return found, nil
}

func (c *lightCache) HLen(key string) (int, error) {
	c.mu.RLock()
	fields, ok := c.hashIndex[key]
	if !ok {
		c.mu.RUnlock()
		return 0, nil
	}
	// 复制 field 列表
	fieldList := make([]string, 0, len(fields))
	for f := range fields {
		fieldList = append(fieldList, f)
	}
	c.mu.RUnlock()

	// 检查是否有过期条目，同时计数有效条目
	count := 0
	var expired []string
	for _, field := range fieldList {
		cacheKey := c.hashKey(key, field)
		if _, found := c.cache.Get(cacheKey); found {
			count++
		} else {
			expired = append(expired, field)
		}
	}

	// 清理过期索引
	if len(expired) > 0 {
		c.mu.Lock()
		for _, field := range expired {
			if fields, ok := c.hashIndex[key]; ok {
				delete(fields, field)
				if len(fields) == 0 {
					delete(c.hashIndex, key)
				}
			}
		}
		c.mu.Unlock()
	}

	return count, nil
}

// ==================== 通用操作 ====================

func (c *lightCache) Del(keys ...string) (int, error) {
	deleted := 0

	for _, key := range keys {
		found := false

		// 删除 String 类型的 key
		if _, exists := c.cache.Get(key); exists {
			c.cache.Delete(key)
			found = true
		}

		// 删除 Hash 类型的所有字段
		c.mu.Lock()
		if fields, ok := c.hashIndex[key]; ok && len(fields) > 0 {
			for field := range fields {
				cacheKey := c.hashKey(key, field)
				c.cache.Delete(cacheKey)
			}
			delete(c.hashIndex, key)
			found = true
		}
		c.mu.Unlock()

		if found {
			deleted++
		}
	}

	return deleted, nil
}

func (c *lightCache) Exists(key string) (bool, error) {
	// 检查 String 类型
	if _, found := c.cache.Get(key); found {
		return true, nil
	}

	// 检查 Hash 类型（通过索引快速查找）
	c.mu.RLock()
	fields, ok := c.hashIndex[key]
	c.mu.RUnlock()

	if !ok || len(fields) == 0 {
		return false, nil
	}

	// 至少有一个索引条目，验证是否真正存在（可能已过期）
	c.mu.RLock()
	fieldList := make([]string, 0, len(fields))
	for f := range fields {
		fieldList = append(fieldList, f)
	}
	c.mu.RUnlock()

	for _, field := range fieldList {
		cacheKey := c.hashKey(key, field)
		if _, found := c.cache.Get(cacheKey); found {
			return true, nil
		}
	}

	// 全部过期，清理索引
	c.mu.Lock()
	delete(c.hashIndex, key)
	c.mu.Unlock()

	return false, nil
}

func (c *lightCache) Clear() error {
	c.cache.Flush()
	c.mu.Lock()
	c.hashIndex = make(map[string]map[string]struct{})
	c.mu.Unlock()
	return nil
}

func (c *lightCache) Close() error {
	c.cache.Flush()
	c.mu.Lock()
	c.hashIndex = make(map[string]map[string]struct{})
	c.mu.Unlock()
	return nil
}
