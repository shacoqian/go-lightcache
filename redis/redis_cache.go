package redis

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"github.com/redis/go-redis/v9"
)

// unmarshalWithNumber 使用 UseNumber 解码 JSON，保留数字精度
func unmarshalWithNumber(data []byte) (interface{}, error) {
	dec := json.NewDecoder(bytes.NewReader(data))
	dec.UseNumber()
	var value interface{}
	if err := dec.Decode(&value); err != nil {
		return nil, fmt.Errorf("unmarshal error: %w", err)
	}
	return value, nil
}

// redisCache 是 Cache 接口的 Redis 实现
// Hash 操作使用独立 key 实现字段级别过期
type redisCache struct {
	client *redis.Client
	ctx    context.Context
}

// New 创建一个新的 Redis Cache 实例
func New(client *redis.Client) *redisCache {
	return &redisCache{
		client: client,
		ctx:    context.Background(),
	}
}

// NewWithContext 创建一个带自定义 context 的 Redis Cache 实例
func NewWithContext(client *redis.Client, ctx context.Context) *redisCache {
	return &redisCache{
		client: client,
		ctx:    ctx,
	}
}

// ==================== String 类型操作 ====================

func (r *redisCache) Set(key string, value interface{}) bool {
	data, err := json.Marshal(value)
	if err != nil {
		return false
	}
	return r.client.Set(r.ctx, key, data, 0).Err() == nil
}

func (r *redisCache) SetEx(key string, value interface{}, expiration time.Duration) bool {
	data, err := json.Marshal(value)
	if err != nil {
		return false
	}

	if expiration <= 0 {
		expiration = 0
	} else if expiration < time.Millisecond {
		expiration = time.Millisecond
	}

	return r.client.Set(r.ctx, key, data, expiration).Err() == nil
}

func (r *redisCache) Get(key string) (interface{}, bool) {
	data, err := r.client.Get(r.ctx, key).Bytes()
	if err != nil {
		return nil, false
	}

	value, err := unmarshalWithNumber(data)
	if err != nil {
		return nil, false
	}

	return value, true
}

// ==================== Hash 类型操作（独立 Key 实现）====================

// hashKey 生成 Hash 字段的独立 Redis key
func (r *redisCache) hashKey(key, field string) string {
	return "h\x00" + key + "\x00" + field
}

func (r *redisCache) HSet(key, field string, value interface{}) bool {
	data, err := json.Marshal(value)
	if err != nil {
		return false
	}

	hashKey := r.hashKey(key, field)
	return r.client.Set(r.ctx, hashKey, data, 0).Err() == nil
}

func (r *redisCache) HSetEx(key, field string, value interface{}, expiration time.Duration) bool {
	data, err := json.Marshal(value)
	if err != nil {
		return false
	}

	hashKey := r.hashKey(key, field)

	if expiration <= 0 {
		expiration = 0
	} else if expiration < time.Millisecond {
		expiration = time.Millisecond
	}

	return r.client.Set(r.ctx, hashKey, data, expiration).Err() == nil
}

func (r *redisCache) HGet(key, field string) (interface{}, bool) {
	hashKey := r.hashKey(key, field)

	data, err := r.client.Get(r.ctx, hashKey).Bytes()
	if err != nil {
		return nil, false
	}

	value, err := unmarshalWithNumber(data)
	if err != nil {
		return nil, false
	}

	return value, true
}

func (r *redisCache) HGetAll(key string) (map[string]interface{}, bool) {
	pattern := r.hashKey(key, "*")

	var cursor uint64
	var keys []string

	for {
		var scanKeys []string
		var err error

		scanKeys, cursor, err = r.client.Scan(r.ctx, cursor, pattern, 100).Result()
		if err != nil {
			return nil, false
		}

		keys = append(keys, scanKeys...)

		if cursor == 0 {
			break
		}
	}

	if len(keys) == 0 {
		return nil, false
	}

	result := make(map[string]interface{})
	prefix := "h\x00" + key + "\x00"

	for _, fullKey := range keys {
		field := strings.TrimPrefix(fullKey, prefix)

		data, err := r.client.Get(r.ctx, fullKey).Bytes()
		if err != nil {
			continue
		}

		value, err := unmarshalWithNumber(data)
		if err != nil {
			continue
		}

		result[field] = value
	}

	return result, true
}

func (r *redisCache) HDel(key string, fields ...string) (int, bool) {
	if len(fields) == 0 {
		return 0, true
	}

	keys := make([]string, len(fields))
	for i, field := range fields {
		keys[i] = r.hashKey(key, field)
	}

	deleted, err := r.client.Del(r.ctx, keys...).Result()
	if err != nil {
		return 0, false
	}

	return int(deleted), true
}

func (r *redisCache) HExists(key, field string) bool {
	hashKey := r.hashKey(key, field)

	exists, err := r.client.Exists(r.ctx, hashKey).Result()
	if err != nil {
		return false
	}

	return exists > 0
}

func (r *redisCache) HLen(key string) int {
	pattern := r.hashKey(key, "*")

	var cursor uint64
	count := 0

	for {
		keys, newCursor, err := r.client.Scan(r.ctx, cursor, pattern, 100).Result()
		if err != nil {
			return 0
		}

		if len(keys) > 0 {
			existsCount, err := r.client.Exists(r.ctx, keys...).Result()
			if err != nil {
				return 0
			}
			count += int(existsCount)
		}

		cursor = newCursor
		if cursor == 0 {
			break
		}
	}

	return count
}

// ==================== 通用操作 ====================

func (r *redisCache) Del(keys ...string) int {
	if len(keys) == 0 {
		return 0
	}

	totalDeleted := 0

	for _, key := range keys {
		found := false

		// 删除 String key
		if deleted, err := r.client.Del(r.ctx, key).Result(); err == nil && deleted > 0 {
			found = true
		}

		// 删除 Hash 字段
		pattern := r.hashKey(key, "*")
		var cursor uint64
		for {
			hashKeys, newCursor, err := r.client.Scan(r.ctx, cursor, pattern, 100).Result()
			if err != nil {
				break
			}

			if len(hashKeys) > 0 {
				if deleted, err := r.client.Del(r.ctx, hashKeys...).Result(); err == nil && deleted > 0 {
					found = true
				}
			}

			cursor = newCursor
			if cursor == 0 {
				break
			}
		}

		if found {
			totalDeleted++
		}
	}

	return totalDeleted
}

func (r *redisCache) Exists(key string) bool {
	exists, err := r.client.Exists(r.ctx, key).Result()
	if err != nil {
		return false
	}

	if exists > 0 {
		return true
	}

	pattern := r.hashKey(key, "*")
	keys, _, err := r.client.Scan(r.ctx, 0, pattern, 1).Result()
	if err != nil {
		return false
	}

	return len(keys) > 0
}

func (r *redisCache) Clear() {
	r.client.FlushDB(r.ctx)
}

func (r *redisCache) Close() {
	r.client.Close()
}
