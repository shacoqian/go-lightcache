package memory

import (
	"go-lightcache/common"
	"testing"
	"time"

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

	err := c.Set("key1", "value1")
	require.NoError(t, err)

	val, err := c.Get("key1")
	require.NoError(t, err)
	assert.Equal(t, "value1", val)
}

func TestSet_OverwriteExistingKey(t *testing.T) {
	c := newTestCache()
	defer c.Close()

	c.Set("key1", "old")
	c.Set("key1", "new")

	val, err := c.Get("key1")
	require.NoError(t, err)
	assert.Equal(t, "new", val)
}

func TestGet_KeyNotFound(t *testing.T) {
	c := newTestCache()
	defer c.Close()

	_, err := c.Get("nonexistent")
	assert.ErrorIs(t, err, common.ErrKeyNotFound)
}

func TestSetEx_WithExpiration(t *testing.T) {
	c := New(common.Config{
		DefaultExpiration: time.Minute,
		CleanupInterval:   100 * time.Millisecond,
	})
	defer c.Close()

	err := c.SetEx("expire_key", "value", 1)
	require.NoError(t, err)

	val, err := c.Get("expire_key")
	require.NoError(t, err)
	assert.Equal(t, "value", val)

	time.Sleep(1500 * time.Millisecond)

	_, err = c.Get("expire_key")
	assert.ErrorIs(t, err, common.ErrKeyNotFound)
}

func TestSetEx_ZeroSeconds_NoExpiration(t *testing.T) {
	c := newTestCache()
	defer c.Close()

	err := c.SetEx("key", "value", 0)
	require.NoError(t, err)

	val, err := c.Get("key")
	require.NoError(t, err)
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
		err := c.Set(tt.key, tt.value)
		require.NoError(t, err)

		val, err := c.Get(tt.key)
		require.NoError(t, err)
		assert.Equal(t, tt.value, val, "key: %s", tt.key)
	}
}

// ==================== Hash 类型操作 ====================

func TestHSet_And_HGet(t *testing.T) {
	c := newTestCache()
	defer c.Close()

	err := c.HSet("hash1", "field1", "value1")
	require.NoError(t, err)

	val, err := c.HGet("hash1", "field1")
	require.NoError(t, err)
	assert.Equal(t, "value1", val)
}

func TestHGet_FieldNotFound(t *testing.T) {
	c := newTestCache()
	defer c.Close()

	_, err := c.HGet("hash1", "nonexistent")
	assert.ErrorIs(t, err, common.ErrFieldNotFound)
}

func TestHSet_OverwriteField(t *testing.T) {
	c := newTestCache()
	defer c.Close()

	c.HSet("hash1", "field1", "old")
	c.HSet("hash1", "field1", "new")

	val, err := c.HGet("hash1", "field1")
	require.NoError(t, err)
	assert.Equal(t, "new", val)
}

func TestHSetEx_WithExpiration(t *testing.T) {
	c := New(common.Config{
		DefaultExpiration: time.Minute,
		CleanupInterval:   100 * time.Millisecond,
	})
	defer c.Close()

	err := c.HSetEx("hash1", "field1", "value", 1)
	require.NoError(t, err)

	val, err := c.HGet("hash1", "field1")
	require.NoError(t, err)
	assert.Equal(t, "value", val)

	time.Sleep(1500 * time.Millisecond)

	_, err = c.HGet("hash1", "field1")
	assert.ErrorIs(t, err, common.ErrFieldNotFound)
}

func TestHSetEx_ZeroSeconds(t *testing.T) {
	c := newTestCache()
	defer c.Close()

	err := c.HSetEx("hash1", "field1", "value", 0)
	require.NoError(t, err)

	val, err := c.HGet("hash1", "field1")
	require.NoError(t, err)
	assert.Equal(t, "value", val)
}

func TestHGetAll(t *testing.T) {
	c := newTestCache()
	defer c.Close()

	c.HSet("hash1", "f1", "v1")
	c.HSet("hash1", "f2", "v2")
	c.HSet("hash1", "f3", "v3")

	result, err := c.HGetAll("hash1")
	require.NoError(t, err)
	assert.Len(t, result, 3)
	assert.Equal(t, "v1", result["f1"])
	assert.Equal(t, "v2", result["f2"])
	assert.Equal(t, "v3", result["f3"])
}

func TestHGetAll_KeyNotFound(t *testing.T) {
	c := newTestCache()
	defer c.Close()

	_, err := c.HGetAll("nonexistent")
	assert.ErrorIs(t, err, common.ErrKeyNotFound)
}

func TestHGetAll_DoesNotIncludeOtherHash(t *testing.T) {
	c := newTestCache()
	defer c.Close()

	c.HSet("hash1", "f1", "v1")
	c.HSet("hash2", "f2", "v2")

	result, err := c.HGetAll("hash1")
	require.NoError(t, err)
	assert.Len(t, result, 1)
	assert.Equal(t, "v1", result["f1"])
}

func TestHDel(t *testing.T) {
	c := newTestCache()
	defer c.Close()

	c.HSet("hash1", "f1", "v1")
	c.HSet("hash1", "f2", "v2")
	c.HSet("hash1", "f3", "v3")

	deleted, err := c.HDel("hash1", "f1", "f2")
	require.NoError(t, err)
	assert.Equal(t, 2, deleted)

	_, err = c.HGet("hash1", "f1")
	assert.ErrorIs(t, err, common.ErrFieldNotFound)

	val, err := c.HGet("hash1", "f3")
	require.NoError(t, err)
	assert.Equal(t, "v3", val)
}

func TestHDel_NonexistentField(t *testing.T) {
	c := newTestCache()
	defer c.Close()

	c.HSet("hash1", "f1", "v1")

	deleted, err := c.HDel("hash1", "nonexistent")
	require.NoError(t, err)
	assert.Equal(t, 0, deleted)
}

func TestHDel_EmptyFields(t *testing.T) {
	c := newTestCache()
	defer c.Close()

	deleted, err := c.HDel("hash1")
	require.NoError(t, err)
	assert.Equal(t, 0, deleted)
}

func TestHExists(t *testing.T) {
	c := newTestCache()
	defer c.Close()

	c.HSet("hash1", "f1", "v1")

	exists, err := c.HExists("hash1", "f1")
	require.NoError(t, err)
	assert.True(t, exists)

	exists, err = c.HExists("hash1", "nonexistent")
	require.NoError(t, err)
	assert.False(t, exists)
}

func TestHLen(t *testing.T) {
	c := newTestCache()
	defer c.Close()

	c.HSet("hash1", "f1", "v1")
	c.HSet("hash1", "f2", "v2")

	length, err := c.HLen("hash1")
	require.NoError(t, err)
	assert.Equal(t, 2, length)
}

func TestHLen_EmptyHash(t *testing.T) {
	c := newTestCache()
	defer c.Close()

	length, err := c.HLen("nonexistent")
	require.NoError(t, err)
	assert.Equal(t, 0, length)
}

// ==================== 通用操作 ====================

func TestDel_StringKey(t *testing.T) {
	c := newTestCache()
	defer c.Close()

	c.Set("key1", "value1")
	c.Set("key2", "value2")

	deleted, err := c.Del("key1")
	require.NoError(t, err)
	assert.Equal(t, 1, deleted)

	_, err = c.Get("key1")
	assert.ErrorIs(t, err, common.ErrKeyNotFound)

	val, err := c.Get("key2")
	require.NoError(t, err)
	assert.Equal(t, "value2", val)
}

func TestDel_HashKey(t *testing.T) {
	c := newTestCache()
	defer c.Close()

	c.HSet("hash1", "f1", "v1")
	c.HSet("hash1", "f2", "v2")

	deleted, err := c.Del("hash1")
	require.NoError(t, err)
	assert.Equal(t, 1, deleted) // hash key 也计入删除计数

	_, err = c.HGet("hash1", "f1")
	assert.ErrorIs(t, err, common.ErrFieldNotFound)

	_, err = c.HGet("hash1", "f2")
	assert.ErrorIs(t, err, common.ErrFieldNotFound)
}

func TestDel_MultipleKeys(t *testing.T) {
	c := newTestCache()
	defer c.Close()

	c.Set("k1", "v1")
	c.Set("k2", "v2")
	c.Set("k3", "v3")

	deleted, err := c.Del("k1", "k2", "nonexistent")
	require.NoError(t, err)
	assert.Equal(t, 2, deleted)
}

func TestDel_NonexistentKey(t *testing.T) {
	c := newTestCache()
	defer c.Close()

	deleted, err := c.Del("nonexistent")
	require.NoError(t, err)
	assert.Equal(t, 0, deleted)
}

func TestExists_StringKey(t *testing.T) {
	c := newTestCache()
	defer c.Close()

	c.Set("key1", "value1")

	exists, err := c.Exists("key1")
	require.NoError(t, err)
	assert.True(t, exists)

	exists, err = c.Exists("nonexistent")
	require.NoError(t, err)
	assert.False(t, exists)
}

func TestExists_HashKey(t *testing.T) {
	c := newTestCache()
	defer c.Close()

	c.HSet("hash1", "f1", "v1")

	exists, err := c.Exists("hash1")
	require.NoError(t, err)
	assert.True(t, exists)
}

func TestClear(t *testing.T) {
	c := newTestCache()
	defer c.Close()

	c.Set("k1", "v1")
	c.Set("k2", "v2")
	c.HSet("hash1", "f1", "v1")

	err := c.Clear()
	require.NoError(t, err)

	_, err = c.Get("k1")
	assert.ErrorIs(t, err, common.ErrKeyNotFound)
	_, err = c.Get("k2")
	assert.ErrorIs(t, err, common.ErrKeyNotFound)
	_, err = c.HGet("hash1", "f1")
	assert.ErrorIs(t, err, common.ErrFieldNotFound)
}

func TestClose(t *testing.T) {
	c := newTestCache()
	err := c.Close()
	require.NoError(t, err)
}

// ==================== 构造函数 ====================

func TestNewDefault(t *testing.T) {
	c := NewDefault()
	require.NotNil(t, c)
	defer c.Close()

	err := c.Set("test", "value")
	require.NoError(t, err)

	val, err := c.Get("test")
	require.NoError(t, err)
	assert.Equal(t, "value", val)
}

func TestNew_CustomConfig(t *testing.T) {
	c := New(common.Config{
		DefaultExpiration: time.Hour,
		CleanupInterval:   time.Hour,
	})
	require.NotNil(t, c)
	defer c.Close()

	err := c.Set("test", "value")
	require.NoError(t, err)

	val, err := c.Get("test")
	require.NoError(t, err)
	assert.Equal(t, "value", val)
}

// ==================== hashKey 分隔符冲突测试 ====================

func TestHashKey_NoCollisionWithColon(t *testing.T) {
	c := newTestCache()
	defer c.Close()

	// 旧实现用 ":" 分隔会导致 HSet("a:b", "c", ...) 和 HSet("a", "b:c", ...) 冲突
	c.HSet("a:b", "c", "val1")
	c.HSet("a", "b:c", "val2")

	v1, err := c.HGet("a:b", "c")
	require.NoError(t, err)
	assert.Equal(t, "val1", v1)

	v2, err := c.HGet("a", "b:c")
	require.NoError(t, err)
	assert.Equal(t, "val2", v2)
}

// ==================== Hash 与 String 隔离性 ====================

func TestStringAndHash_Isolation(t *testing.T) {
	c := newTestCache()
	defer c.Close()

	// 设置同名的 string key 和 hash key
	c.Set("mykey", "string_value")
	c.HSet("mykey", "field", "hash_value")

	// 两者应该互不影响
	sVal, err := c.Get("mykey")
	require.NoError(t, err)
	assert.Equal(t, "string_value", sVal)

	hVal, err := c.HGet("mykey", "field")
	require.NoError(t, err)
	assert.Equal(t, "hash_value", hVal)
}
