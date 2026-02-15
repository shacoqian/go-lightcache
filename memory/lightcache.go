package memory

import (
	"sync"
	"time"

	"github.com/shacoqian/go-lightcache/cache"
	"github.com/shacoqian/go-lightcache/common"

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

func (c *lightCache) Set(key string, value interface{}) bool {
	c.cache.Set(key, value, gocache.NoExpiration)
	return true
}

func (c *lightCache) SetEx(key string, value interface{}, expiration time.Duration) bool {
	if expiration <= 0 {
		expiration = gocache.NoExpiration
	} else if expiration < time.Millisecond {
		expiration = time.Millisecond
	}
	c.cache.Set(key, value, expiration)
	return true
}

func (c *lightCache) Get(key string) (interface{}, bool) {
	value, found := c.cache.Get(key)
	if !found {
		return nil, false
	}
	return value, true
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

func (c *lightCache) HSet(key, field string, value interface{}) bool {
	cacheKey := c.hashKey(key, field)
	c.cache.Set(cacheKey, value, gocache.NoExpiration)
	c.addHashIndex(key, field)
	return true
}

func (c *lightCache) HSetEx(key, field string, value interface{}, expiration time.Duration) bool {
	cacheKey := c.hashKey(key, field)

	if expiration <= 0 {
		expiration = gocache.NoExpiration
	} else if expiration < time.Millisecond {
		expiration = time.Millisecond
	}

	c.cache.Set(cacheKey, value, expiration)
	c.addHashIndex(key, field)
	return true
}

func (c *lightCache) HGet(key, field string) (interface{}, bool) {
	cacheKey := c.hashKey(key, field)

	value, found := c.cache.Get(cacheKey)
	if !found {
		c.removeHashIndex(key, field)
		return nil, false
	}

	return value, true
}

func (c *lightCache) HGetAll(key string) (map[string]interface{}, bool) {
	c.mu.RLock()
	fields, ok := c.hashIndex[key]
	if !ok || len(fields) == 0 {
		c.mu.RUnlock()
		return nil, false
	}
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
		return nil, false
	}

	return result, true
}

func (c *lightCache) HDel(key string, fields ...string) (int, bool) {
	if len(fields) == 0 {
		return 0, true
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

	return deleted, true
}

func (c *lightCache) HExists(key, field string) bool {
	cacheKey := c.hashKey(key, field)
	_, found := c.cache.Get(cacheKey)
	if !found {
		c.removeHashIndex(key, field)
	}
	return found
}

func (c *lightCache) HLen(key string) int {
	c.mu.RLock()
	fields, ok := c.hashIndex[key]
	if !ok {
		c.mu.RUnlock()
		return 0
	}
	fieldList := make([]string, 0, len(fields))
	for f := range fields {
		fieldList = append(fieldList, f)
	}
	c.mu.RUnlock()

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

	return count
}

// ==================== 通用操作 ====================

func (c *lightCache) Del(keys ...string) int {
	deleted := 0

	for _, key := range keys {
		found := false

		if _, exists := c.cache.Get(key); exists {
			c.cache.Delete(key)
			found = true
		}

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

	return deleted
}

func (c *lightCache) Exists(key string) bool {
	if _, found := c.cache.Get(key); found {
		return true
	}

	c.mu.RLock()
	fields, ok := c.hashIndex[key]
	c.mu.RUnlock()

	if !ok || len(fields) == 0 {
		return false
	}

	c.mu.RLock()
	fieldList := make([]string, 0, len(fields))
	for f := range fields {
		fieldList = append(fieldList, f)
	}
	c.mu.RUnlock()

	for _, field := range fieldList {
		cacheKey := c.hashKey(key, field)
		if _, found := c.cache.Get(cacheKey); found {
			return true
		}
	}

	c.mu.Lock()
	delete(c.hashIndex, key)
	c.mu.Unlock()

	return false
}

func (c *lightCache) Clear() {
	c.cache.Flush()
	c.mu.Lock()
	c.hashIndex = make(map[string]map[string]struct{})
	c.mu.Unlock()
}

func (c *lightCache) Close() {
	c.cache.Flush()
	c.mu.Lock()
	c.hashIndex = make(map[string]map[string]struct{})
	c.mu.Unlock()
}
