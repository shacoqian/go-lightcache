# go-lightcache

轻量级 Go 缓存库，提供统一的 `ICache` 接口，支持内存缓存和 Redis 两种后端，API 设计参考 Redis 风格。

## 特性

- 统一接口：内存和 Redis 后端使用相同的 `ICache` 接口，可无缝切换
- 支持 String 和 Hash 两种数据类型
- 支持 TTL 过期
- 泛型类型安全读取（`GetAs[T]` / `HGetAs[T]`）
- 全局单例模式，开箱即用
- 并发安全

## 安装

```bash
go get go-lightcache
```

## 快速开始

### 使用全局单例

```go
import "go-lightcache"

// 直接使用，默认内存缓存（5分钟过期，10分钟清理）
c := lightcache.GetLightCache()

// String 操作
c.Set("name", "Alice")
c.SetEx("token", "abc123", 3600) // 1小时过期

val, err := c.Get("name") // interface{}, error

// 类型安全读取
name, err := lightcache.GetString(c, "name")     // "Alice", nil
count, err := lightcache.GetInt(c, "count")       // int, error
user, err := lightcache.GetAs[User](c, "user:1")  // User, error
```

### Hash 操作

```go
c := lightcache.GetLightCache()

// 写入
c.HSet("user:1", "name", "Alice")
c.HSet("user:1", "age", 30)
c.HSetEx("user:1", "session", "xyz", 1800) // 单字段30分钟过期

// 读取
name, err := lightcache.HGetString(c, "user:1", "name")
age, err := lightcache.HGetInt(c, "user:1", "age")
all, err := c.HGetAll("user:1") // map[string]interface{}

// 其他
exists, _ := c.HExists("user:1", "name") // true
length, _ := c.HLen("user:1")            // 3
c.HDel("user:1", "session")
```

### 通用操作

```go
c.Exists("user:1")          // 检查 key 是否存在（String 或 Hash）
c.Del("user:1", "user:2")   // 删除 key（同时清理关联的 Hash 字段）
c.Clear()                    // 清空所有缓存
c.Close()                    // 关闭并释放资源
```

### 自定义配置

```go
import (
    "go-lightcache/common"
    "go-lightcache/memory"
    "time"
)

c := memory.New(common.Config{
    DefaultExpiration: 30 * time.Minute,
    CleanupInterval:   time.Hour,
})
```

### 切换到 Redis

```go
import (
    "go-lightcache"
    lcredis "go-lightcache/redis"
    "github.com/redis/go-redis/v9"
)

client := redis.NewClient(&redis.Options{
    Addr: "localhost:6379",
})

rc := lcredis.New(client)
lightcache.SetLightCache(rc) // 替换全局单例
```

### 替换全局单例

```go
// SetLightCache 可以在 GetLightCache 之前或之后调用
// 调用后 GetLightCache 返回的就是你设置的实例
lightcache.SetLightCache(myCache)

// 重置单例（主要用于测试）
lightcache.Reset()
```

## 接口定义

```go
type ICache interface {
    // String
    Set(key string, value interface{}) error
    SetEx(key string, value interface{}, seconds int) error
    Get(key string) (interface{}, error)

    // Hash
    HSet(key, field string, value interface{}) error
    HSetEx(key, field string, value interface{}, seconds int) error
    HGet(key, field string) (interface{}, error)
    HGetAll(key string) (map[string]interface{}, error)
    HDel(key string, fields ...string) (int, error)
    HExists(key, field string) (bool, error)
    HLen(key string) (int, error)

    // 通用
    Del(keys ...string) (int, error)
    Exists(key string) (bool, error)
    Clear() error
    Close() error
}
```

## 泛型辅助函数

| 函数 | 说明 |
|------|------|
| `GetAs[T](c, key)` | 获取并转换为任意类型 T |
| `GetString(c, key)` | 获取 string |
| `GetInt(c, key)` | 获取 int |
| `GetInt64(c, key)` | 获取 int64 |
| `GetFloat64(c, key)` | 获取 float64 |
| `GetBool(c, key)` | 获取 bool |
| `HGetAs[T](c, key, field)` | Hash 字段转换为任意类型 T |
| `HGetString(c, key, field)` | Hash 字段获取 string |
| `HGetInt(c, key, field)` | Hash 字段获取 int |
| `HGetInt64(c, key, field)` | Hash 字段获取 int64 |
| `HGetFloat64(c, key, field)` | Hash 字段获取 float64 |
| `HGetBool(c, key, field)` | Hash 字段获取 bool |

类型转换逻辑：直接类型断言 > 指针解引用 > `json.Number`/`float64` 数字转换。

## 错误处理

```go
import "go-lightcache/common"

val, err := c.Get("key")
if errors.Is(err, common.ErrKeyNotFound) {
    // key 不存在
}

val, err = c.HGet("hash", "field")
if errors.Is(err, common.ErrFieldNotFound) {
    // 字段不存在
}

name, err := lightcache.GetAs[string](c, "key")
if errors.Is(err, common.ErrTypeAssertion) {
    // 类型不匹配
}
```

## 项目结构

```
go-lightcache/
├── cache/
│   └── icache.go          # ICache 接口定义
├── common/
│   ├── config.go          # 配置结构体
│   └── errors.go          # 错误定义
├── memory/
│   ├── lightcache.go      # 内存实现（go-cache + hashIndex）
│   └── lightcache_test.go
├── redis/
│   └── redis_cache.go     # Redis 实现（go-redis）
├── lightcache.go          # NewDefault 入口
├── instance.go            # 全局单例管理
├── util.go                # 泛型辅助函数（GetAs/HGetAs）
├── instance_test.go
├── util_test.go
├── go.mod
└── go.sum
```

## 运行测试

```bash
# 测试内存实现和工具函数（不需要 Redis）
go test ./memory/ ./. -v

# 测试全部（需要 Redis）
go test ./... -v
```

## License

MIT
