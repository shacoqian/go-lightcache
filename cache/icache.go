package cache

// Cache 缓存接口
// 设计参考 Redis API，支持 String 和 Hash 两种数据类型
type ICache interface {
	// ==================== String 类型操作 ====================

	// Set 设置键值对（永不过期）
	Set(key string, value interface{}) error

	// SetEx 设置键值对（带过期时间，单位：秒）
	SetEx(key string, value interface{}, seconds int) error

	// Get 获取值
	// 返回 ErrKeyNotFound 如果键不存在
	Get(key string) (interface{}, error)

	// ==================== Hash 类型操作 ====================

	// HSet 设置 Hash 字段（永不过期）
	HSet(key, field string, value interface{}) error

	// HSetEx 设置 Hash 字段（带过期时间，单位：秒）
	// 注意：过期时间是针对单个字段的，不是整个 Hash
	HSetEx(key, field string, value interface{}, seconds int) error

	// HGet 获取 Hash 字段
	// 返回 ErrKeyNotFound 如果 Hash 不存在
	// 返回 ErrFieldNotFound 如果字段不存在
	HGet(key, field string) (interface{}, error)

	// HGetAll 获取 Hash 所有字段
	// 返回 ErrKeyNotFound 如果 Hash 不存在
	// 返回空 map 如果 Hash 存在但没有字段
	HGetAll(key string) (map[string]interface{}, error)

	// HDel 删除 Hash 字段
	// 返回实际删除的字段数量
	HDel(key string, fields ...string) (int, error)

	// HExists 检查 Hash 字段是否存在
	HExists(key, field string) (bool, error)

	// HLen 获取 Hash 字段数量
	HLen(key string) (int, error)

	// ==================== 通用操作 ====================

	// Del 删除键（支持 String 和 Hash）
	// 返回实际删除的键数量
	Del(keys ...string) (int, error)

	// Exists 检查键是否存在
	Exists(key string) (bool, error)

	// Clear 清空所有缓存
	Clear() error

	// Close 关闭缓存，释放资源（可选实现）
	Close() error
}
