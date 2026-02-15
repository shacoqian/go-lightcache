package memory

import (
	"testing"
	"time"

	"github.com/shacoqian/go-lightcache/common"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func newTestCache() *lightCache {
	return New(common.Config{
		DefaultExpiration: 5 * time.Minute,
		CleanupInterval:   10 * time.Minute,
	}).(*lightCache)
}

// ==================== String 类型操作 ====================

func TestSet_And_Get(t *testing.T) {
	c := newTestCache()
	defer c.Close()

	ok := c.Set("key1", "value1")
	assert.True(t, ok)

	val, ok := c.Get("key1")
	assert.True(t, ok)
	assert.Equal(t, "value1", val)
}

func TestSet_OverwriteExistingKey(t *testing.T) {
	c := newTestCache()
	defer c.Close()

	c.Set("key1", "old")
	c.Set("key1", "new")

	val, ok := c.Get("key1")
	assert.True(t, ok)
	assert.Equal(t, "new", val)
}

func TestGet_KeyNotFound(t *testing.T) {
	c := newTestCache()
	defer c.Close()

	_, ok := c.Get("nonexistent")
	assert.False(t, ok)
}

func TestSetEx_WithExpiration(t *testing.T) {
	c := New(common.Config{
		DefaultExpiration: time.Minute,
		CleanupInterval:   100 * time.Millisecond,
	})
	defer c.Close()

	ok := c.SetEx("expire_key", "value", 1*time.Second)
	assert.True(t, ok)

	val, ok := c.Get("expire_key")
	assert.True(t, ok)
	assert.Equal(t, "value", val)

	time.Sleep(1500 * time.Millisecond)

	_, ok = c.Get("expire_key")
	assert.False(t, ok)
}

func TestSetEx_ZeroDuration_NoExpiration(t *testing.T) {
	c := newTestCache()
	defer c.Close()

	ok := c.SetEx("key", "value", 0)
	assert.True(t, ok)

	val, ok := c.Get("key")
	assert.True(t, ok)
	assert.Equal(t, "value", val)
}

func TestSet_DifferentValueTypes(t *testing.T) {
	c := newTestCache()
	defer c.Close()

	tests := []struct {
		key   string
		value interface{}
	}{
		{"string", "hello"},
		{"int", 42},
		{"float", 3.14},
		{"bool", true},
		{"slice", []string{"a", "b"}},
		{"map", map[string]int{"x": 1}},
		{"nil", nil},
	}

	for _, tt := range tests {
		ok := c.Set(tt.key, tt.value)
		assert.True(t, ok)

		val, ok := c.Get(tt.key)
		assert.True(t, ok)
		assert.Equal(t, tt.value, val, "key: %s", tt.key)
	}
}

// ==================== Hash 类型操作 ====================

func TestHSet_And_HGet(t *testing.T) {
	c := newTestCache()
	defer c.Close()

	ok := c.HSet("hash1", "field1", "value1")
	assert.True(t, ok)

	val, ok := c.HGet("hash1", "field1")
	assert.True(t, ok)
	assert.Equal(t, "value1", val)
}

func TestHGet_FieldNotFound(t *testing.T) {
	c := newTestCache()
	defer c.Close()

	_, ok := c.HGet("hash1", "nonexistent")
	assert.False(t, ok)
}

func TestHSet_OverwriteField(t *testing.T) {
	c := newTestCache()
	defer c.Close()

	c.HSet("hash1", "field1", "old")
	c.HSet("hash1", "field1", "new")

	val, ok := c.HGet("hash1", "field1")
	assert.True(t, ok)
	assert.Equal(t, "new", val)
}

func TestHSetEx_WithExpiration(t *testing.T) {
	c := New(common.Config{
		DefaultExpiration: time.Minute,
		CleanupInterval:   100 * time.Millisecond,
	})
	defer c.Close()

	ok := c.HSetEx("hash1", "field1", "value", 1*time.Second)
	assert.True(t, ok)

	val, ok := c.HGet("hash1", "field1")
	assert.True(t, ok)
	assert.Equal(t, "value", val)

	time.Sleep(1500 * time.Millisecond)

	_, ok = c.HGet("hash1", "field1")
	assert.False(t, ok)
}

func TestHSetEx_ZeroDuration(t *testing.T) {
	c := newTestCache()
	defer c.Close()

	ok := c.HSetEx("hash1", "field1", "value", 0)
	assert.True(t, ok)

	val, ok := c.HGet("hash1", "field1")
	assert.True(t, ok)
	assert.Equal(t, "value", val)
}

func TestHGetAll(t *testing.T) {
	c := newTestCache()
	defer c.Close()

	c.HSet("hash1", "f1", "v1")
	c.HSet("hash1", "f2", "v2")
	c.HSet("hash1", "f3", "v3")

	result, ok := c.HGetAll("hash1")
	assert.True(t, ok)
	assert.Len(t, result, 3)
	assert.Equal(t, "v1", result["f1"])
	assert.Equal(t, "v2", result["f2"])
	assert.Equal(t, "v3", result["f3"])
}

func TestHGetAll_KeyNotFound(t *testing.T) {
	c := newTestCache()
	defer c.Close()

	_, ok := c.HGetAll("nonexistent")
	assert.False(t, ok)
}

func TestHGetAll_DoesNotIncludeOtherHash(t *testing.T) {
	c := newTestCache()
	defer c.Close()

	c.HSet("hash1", "f1", "v1")
	c.HSet("hash2", "f2", "v2")

	result, ok := c.HGetAll("hash1")
	assert.True(t, ok)
	assert.Len(t, result, 1)
	assert.Equal(t, "v1", result["f1"])
}

func TestHDel(t *testing.T) {
	c := newTestCache()
	defer c.Close()

	c.HSet("hash1", "f1", "v1")
	c.HSet("hash1", "f2", "v2")
	c.HSet("hash1", "f3", "v3")

	deleted, ok := c.HDel("hash1", "f1", "f2")
	assert.True(t, ok)
	assert.Equal(t, 2, deleted)

	_, ok = c.HGet("hash1", "f1")
	assert.False(t, ok)

	val, ok := c.HGet("hash1", "f3")
	assert.True(t, ok)
	assert.Equal(t, "v3", val)
}

func TestHDel_NonexistentField(t *testing.T) {
	c := newTestCache()
	defer c.Close()

	c.HSet("hash1", "f1", "v1")

	deleted, ok := c.HDel("hash1", "nonexistent")
	assert.True(t, ok)
	assert.Equal(t, 0, deleted)
}

func TestHDel_EmptyFields(t *testing.T) {
	c := newTestCache()
	defer c.Close()

	deleted, ok := c.HDel("hash1")
	assert.True(t, ok)
	assert.Equal(t, 0, deleted)
}

func TestHExists(t *testing.T) {
	c := newTestCache()
	defer c.Close()

	c.HSet("hash1", "f1", "v1")

	assert.True(t, c.HExists("hash1", "f1"))
	assert.False(t, c.HExists("hash1", "nonexistent"))
}

func TestHLen(t *testing.T) {
	c := newTestCache()
	defer c.Close()

	c.HSet("hash1", "f1", "v1")
	c.HSet("hash1", "f2", "v2")

	assert.Equal(t, 2, c.HLen("hash1"))
}

func TestHLen_EmptyHash(t *testing.T) {
	c := newTestCache()
	defer c.Close()

	assert.Equal(t, 0, c.HLen("nonexistent"))
}

// ==================== 通用操作 ====================

func TestDel_StringKey(t *testing.T) {
	c := newTestCache()
	defer c.Close()

	c.Set("key1", "value1")
	c.Set("key2", "value2")

	deleted := c.Del("key1")
	assert.Equal(t, 1, deleted)

	_, ok := c.Get("key1")
	assert.False(t, ok)

	val, ok := c.Get("key2")
	assert.True(t, ok)
	assert.Equal(t, "value2", val)
}

func TestDel_HashKey(t *testing.T) {
	c := newTestCache()
	defer c.Close()

	c.HSet("hash1", "f1", "v1")
	c.HSet("hash1", "f2", "v2")

	deleted := c.Del("hash1")
	assert.Equal(t, 1, deleted)

	_, ok := c.HGet("hash1", "f1")
	assert.False(t, ok)

	_, ok = c.HGet("hash1", "f2")
	assert.False(t, ok)
}

func TestDel_MultipleKeys(t *testing.T) {
	c := newTestCache()
	defer c.Close()

	c.Set("k1", "v1")
	c.Set("k2", "v2")
	c.Set("k3", "v3")

	deleted := c.Del("k1", "k2", "nonexistent")
	assert.Equal(t, 2, deleted)
}

func TestDel_NonexistentKey(t *testing.T) {
	c := newTestCache()
	defer c.Close()

	deleted := c.Del("nonexistent")
	assert.Equal(t, 0, deleted)
}

func TestExists_StringKey(t *testing.T) {
	c := newTestCache()
	defer c.Close()

	c.Set("key1", "value1")

	assert.True(t, c.Exists("key1"))
	assert.False(t, c.Exists("nonexistent"))
}

func TestExists_HashKey(t *testing.T) {
	c := newTestCache()
	defer c.Close()

	c.HSet("hash1", "f1", "v1")

	assert.True(t, c.Exists("hash1"))
}

func TestClear(t *testing.T) {
	c := newTestCache()
	defer c.Close()

	c.Set("k1", "v1")
	c.Set("k2", "v2")
	c.HSet("hash1", "f1", "v1")

	c.Clear()

	_, ok := c.Get("k1")
	assert.False(t, ok)
	_, ok = c.Get("k2")
	assert.False(t, ok)
	_, ok = c.HGet("hash1", "f1")
	assert.False(t, ok)
}

func TestClose(t *testing.T) {
	c := newTestCache()
	c.Close()
}

// ==================== 构造函数 ====================

func TestNewDefault(t *testing.T) {
	c := NewDefault()
	require.NotNil(t, c)
	defer c.Close()

	ok := c.Set("test", "value")
	assert.True(t, ok)

	val, ok := c.Get("test")
	assert.True(t, ok)
	assert.Equal(t, "value", val)
}

func TestNew_CustomConfig(t *testing.T) {
	c := New(common.Config{
		DefaultExpiration: time.Hour,
		CleanupInterval:   time.Hour,
	})
	require.NotNil(t, c)
	defer c.Close()

	ok := c.Set("test", "value")
	assert.True(t, ok)

	val, ok := c.Get("test")
	assert.True(t, ok)
	assert.Equal(t, "value", val)
}

// ==================== hashKey 分隔符冲突测试 ====================

func TestHashKey_NoCollisionWithColon(t *testing.T) {
	c := newTestCache()
	defer c.Close()

	c.HSet("a:b", "c", "val1")
	c.HSet("a", "b:c", "val2")

	v1, ok := c.HGet("a:b", "c")
	assert.True(t, ok)
	assert.Equal(t, "val1", v1)

	v2, ok := c.HGet("a", "b:c")
	assert.True(t, ok)
	assert.Equal(t, "val2", v2)
}

// ==================== Hash 与 String 隔离性 ====================

func TestStringAndHash_Isolation(t *testing.T) {
	c := newTestCache()
	defer c.Close()

	c.Set("mykey", "string_value")
	c.HSet("mykey", "field", "hash_value")

	sVal, ok := c.Get("mykey")
	assert.True(t, ok)
	assert.Equal(t, "string_value", sVal)

	hVal, ok := c.HGet("mykey", "field")
	assert.True(t, ok)
	assert.Equal(t, "hash_value", hVal)
}
