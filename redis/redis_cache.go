package redis

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"go-lightcache/cache"
	"go-lightcache/common"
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
func New(client *redis.Client) cache.ICache {
	return &redisCache{
		client: client,
		ctx:    context.Background(),
	}
}

// NewWithContext 创建一个带自定义 context 的 Redis Cache 实例
func NewWithContext(client *redis.Client, ctx context.Context) cache.ICache {
	return &redisCache{
		client: client,
		ctx:    ctx,
	}
}

// ==================== String 类型操作 ====================

func (r *redisCache) Set(key string, value interface{}) error {
	data, err := json.Marshal(value)
	if err != nil {
		return fmt.Errorf("marshal error: %w", err)
	}
	return r.client.Set(r.ctx, key, data, 0).Err()
}

func (r *redisCache) SetEx(key string, value interface{}, seconds int) error {
	data, err := json.Marshal(value)
	if err != nil {
		return fmt.Errorf("marshal error: %w", err)
	}

	var ttl time.Duration
	if seconds > 0 {
		ttl = time.Duration(seconds) * time.Second
	}

	return r.client.Set(r.ctx, key, data, ttl).Err()
}

func (r *redisCache) Get(key string) (interface{}, error) {
	data, err := r.client.Get(r.ctx, key).Bytes()
	if err == redis.Nil {
		return nil, common.ErrKeyNotFound
	}
	if err != nil {
		return nil, err
	}

	value, err := unmarshalWithNumber(data)
	if err != nil {
		return nil, err
	}

	return value, nil
}

// ==================== Hash 类型操作（独立 Key 实现）====================

// hashKey 生成 Hash 字段的独立 Redis key
// 格式: "hashKey:field"
func (r *redisCache) hashKey(key, field string) string {
	return fmt.Sprintf("h:%s:%s", key, field)
}

func (r *redisCache) HSet(key, field string, value interface{}) error {
	data, err := json.Marshal(value)
	if err != nil {
		return fmt.Errorf("marshal error: %w", err)
	}

	hashKey := r.hashKey(key, field)
	return r.client.Set(r.ctx, hashKey, data, 0).Err()
}

func (r *redisCache) HSetEx(key, field string, value interface{}, seconds int) error {
	data, err := json.Marshal(value)
	if err != nil {
		return fmt.Errorf("marshal error: %w", err)
	}

	hashKey := r.hashKey(key, field)

	var ttl time.Duration
	if seconds > 0 {
		ttl = time.Duration(seconds) * time.Second
	}

	// Redis 会自动清理过期的 key，不需要手动清理
	return r.client.Set(r.ctx, hashKey, data, ttl).Err()
}

func (r *redisCache) HGet(key, field string) (interface{}, error) {
	hashKey := r.hashKey(key, field)

	data, err := r.client.Get(r.ctx, hashKey).Bytes()
	if err == redis.Nil {
		// Redis 自动清理过期 key，返回 Nil 表示不存在或已过期
		return nil, common.ErrFieldNotFound
	}
	if err != nil {
		return nil, err
	}

	value, err := unmarshalWithNumber(data)
	if err != nil {
		return nil, err
	}

	return value, nil
}

func (r *redisCache) HGetAll(key string) (map[string]interface{}, error) {
	pattern := r.hashKey(key, "*")

	// 使用 SCAN 而不是 KEYS（生产环境更安全，不会阻塞）
	var cursor uint64
	var keys []string

	for {
		var scanKeys []string
		var err error

		// 每次扫描 100 个 key
		scanKeys, cursor, err = r.client.Scan(r.ctx, cursor, pattern, 100).Result()
		if err != nil {
			return nil, fmt.Errorf("scan error: %w", err)
		}

		keys = append(keys, scanKeys...)

		if cursor == 0 {
			break
		}
	}

	if len(keys) == 0 {
		return nil, common.ErrKeyNotFound
	}

	// 批量获取所有字段的值
	result := make(map[string]interface{})
	prefix := "h:" + key + ":"

	for _, fullKey := range keys {
		// 提取 field 名称
		field := strings.TrimPrefix(fullKey, prefix)

		// 获取值（Redis 会自动跳过过期的 key）
		data, err := r.client.Get(r.ctx, fullKey).Bytes()
		if err == redis.Nil {
			// 过期或不存在，跳过
			continue
		}
		if err != nil {
			// 其他错误，跳过（继续处理其他字段）
			continue
		}

		value, err := unmarshalWithNumber(data)
		if err != nil {
			// 反序列化失败，跳过
			continue
		}

		result[field] = value
	}

	// 如果所有字段都过期了，返回空 map 而不是错误
	return result, nil
}

func (r *redisCache) HDel(key string, fields ...string) (int, error) {
	if len(fields) == 0 {
		return 0, nil
	}

	// 构建所有字段的完整 key
	keys := make([]string, len(fields))
	for i, field := range fields {
		keys[i] = r.hashKey(key, field)
	}

	// 批量删除
	deleted, err := r.client.Del(r.ctx, keys...).Result()
	if err != nil {
		return 0, err
	}

	return int(deleted), nil
}

func (r *redisCache) HExists(key, field string) (bool, error) {
	hashKey := r.hashKey(key, field)

	exists, err := r.client.Exists(r.ctx, hashKey).Result()
	if err != nil {
		return false, err
	}

	return exists > 0, nil
}

func (r *redisCache) HLen(key string) (int, error) {
	pattern := r.hashKey(key, "*")

	// 使用 SCAN 统计数量
	var cursor uint64
	count := 0

	for {
		keys, newCursor, err := r.client.Scan(r.ctx, cursor, pattern, 100).Result()
		if err != nil {
			return 0, fmt.Errorf("scan error: %w", err)
		}

		// 检查这些 key 是否真实存在（可能已过期）
		if len(keys) > 0 {
			existsCount, err := r.client.Exists(r.ctx, keys...).Result()
			if err != nil {
				return 0, err
			}
			count += int(existsCount)
		}

		cursor = newCursor
		if cursor == 0 {
			break
		}
	}

	return count, nil
}

// ==================== 通用操作 ====================

func (r *redisCache) Del(keys ...string) (int, error) {
	if len(keys) == 0 {
		return 0, nil
	}

	// 删除 String 类型的 key
	deleted, err := r.client.Del(r.ctx, keys...).Result()
	if err != nil {
		return 0, err
	}

	// 还需要删除 Hash 类型的字段（key:* 格式）
	for _, key := range keys {
		pattern := r.hashKey(key, "*")

		var cursor uint64
		for {
			hashKeys, newCursor, err := r.client.Scan(r.ctx, cursor, pattern, 100).Result()
			if err != nil {
				// 忽略错误，继续
				break
			}

			if len(hashKeys) > 0 {
				r.client.Del(r.ctx, hashKeys...)
			}

			cursor = newCursor
			if cursor == 0 {
				break
			}
		}
	}

	return int(deleted), nil
}

func (r *redisCache) Exists(key string) (bool, error) {
	// 检查 String 类型
	exists, err := r.client.Exists(r.ctx, key).Result()
	if err != nil {
		return false, err
	}

	if exists > 0 {
		return true, nil
	}

	// 检查 Hash 类型（是否有 key:* 的字段）
	pattern := r.hashKey(key, "*")
	keys, _, err := r.client.Scan(r.ctx, 0, pattern, 1).Result()
	if err != nil {
		return false, err
	}

	return len(keys) > 0, nil
}

func (r *redisCache) Clear() error {
	// 清空当前数据库
	return r.client.FlushDB(r.ctx).Err()
}

func (r *redisCache) Close() error {
	// 关闭 Redis 连接
	return r.client.Close()
}
