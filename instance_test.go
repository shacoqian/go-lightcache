package lightcache

import (
	"testing"
	"time"

	"github.com/shacoqian/go-lightcache/cache"
	"github.com/shacoqian/go-lightcache/common"
	"github.com/shacoqian/go-lightcache/memory"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestGetLightCache_ReturnsSingleton(t *testing.T) {
	Reset()

	c1 := GetLightCache()
	c2 := GetLightCache()

	assert.Same(t, c1, c2)

	Reset()
}

func TestGetLightCache_IsUsable(t *testing.T) {
	Reset()

	c := GetLightCache()
	require.NotNil(t, c)

	ok := c.Set("test_key", "test_value")
	assert.True(t, ok)

	val, ok := c.Get("test_key")
	assert.True(t, ok)
	assert.Equal(t, "test_value", val)

	Reset()
}

func TestSetLightCache_ReplacesInstance(t *testing.T) {
	Reset()

	// 先触发 once.Do 创建默认实例
	_ = GetLightCache()

	// 然后替换为自定义实例
	custom := memory.New(common.Config{
		DefaultExpiration: time.Hour,
		CleanupInterval:   time.Hour,
	})
	SetLightCache(custom)

	// 再次获取应该返回自定义实例（once.Do 已执行完毕，不会再覆盖）
	c := GetLightCache()
	assert.Same(t, custom, c)

	Reset()
}

func TestSetLightCache_BeforeGetLightCache(t *testing.T) {
	Reset()

	// 在 GetLightCache 之前调用 SetLightCache
	custom := memory.New(common.Config{
		DefaultExpiration: time.Hour,
		CleanupInterval:   time.Hour,
	})
	SetLightCache(custom)

	// GetLightCache 不应该覆盖已设置的实例
	c := GetLightCache()
	assert.Same(t, custom, c)

	Reset()
}

func TestReset_ClearsInstance(t *testing.T) {
	Reset()

	c1 := GetLightCache()
	c1.Set("key", "value")

	Reset()

	c2 := GetLightCache()
	// c2 should be a new instance, so old keys should not exist
	_, ok := c2.Get("key")
	assert.False(t, ok)

	Reset()
}

func TestNewDefault_ReturnsICache(t *testing.T) {
	c := NewDefault()
	require.NotNil(t, c)

	// 确认实现了 ICache 接口
	var _ cache.ICache = c

	c.Close()
}
