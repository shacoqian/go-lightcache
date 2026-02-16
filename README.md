# go-lightcache 使用指南

这是一个轻量级 Go 缓存库，支持内存和 Redis 两种后端，API 设计参考 Redis 风格。

## 设计理念：两种使用方式

这个库设计了**两种独立的使用方式**，满足不同的应用场景：

### 方式一：全局单例缓存（Global Singleton）

**使用场景：**
- 整个应用共享一个缓存实例
- 跨模块访问相同的缓存数据
- 简化依赖注入，快速使用

**API：**
```go
import "github.com/shacoqian/go-lightcache"

// 获取全局单例（首次调用自动初始化）
c := lightcache.GetLightCache()

// 设置自定义全局实例（在程序启动时调用）
lightcache.SetLightCache(myCache)

// 重置全局单例（主要用于测试）
lightcache.Reset()
```

**特点：**
- ✅ 开箱即用，无需手动初始化
- ✅ 全局共享，所有代码访问同一实例
- ✅ 线程安全的单例模式（`sync.Once` + `sync.RWMutex`）
- ⚠️ 不适合需要多个独立缓存的场景

---

### 方式二：局部实例缓存（Local Instance）


**API：**
```go
import (
    "github.com/shacoqian/go-lightcache"
    "github.com/shacoqian/go-lightcache/memory"
    "github.com/shacoqian/go-lightcache/common"
    lcredis "github.com/shacoqian/go-lightcache/redis"
)

// 使用默认配置创建内存缓存实例
c := lightcache.NewDefault()  // 或 memory.NewDefault()

// 使用自定义配置创建内存缓存实例
c := memory.New(common.Config{
    DefaultExpiration: 30 * time.Minute,
    CleanupInterval:   time.Hour,
})

// 创建 Redis 缓存实例
client := redis.NewClient(&redis.Options{Addr: "localhost:6379"})
c := lcredis.New(client)
```

**特点：**
- ✅ 完全独立，互不干扰
- ✅ 灵活配置，每个实例可以有不同设置
- ✅ 生命周期可控，需要时创建，使用后可关闭
- ✅ 适合模块化设计和测试隔离

---

### 两种方式对比

| 特性 | 全局单例 | 局部实例 |
|------|---------|---------|
| **初始化** | 自动初始化（首次调用） | 手动创建 |
| **作用域** | 全局共享 | 模块/函数作用域 |
| **依赖注入** | 无需注入，直接使用 | 需要显式传递 |
| **命名空间** | 共享命名空间（需避免冲突） | 独立命名空间 |
| **配置** | 统一配置（或通过 SetLightCache 替换） | 每个实例独立配置 |
| **适用场景** | 简单应用、快速开发 | 复杂应用、模块化设计 |
| **测试隔离** | 需要 Reset()，有竞态风险 | 天然隔离 |

---

### 选择建议

**使用全局单例：**
- 小型应用或 CLI 工具
- 只需要一个缓存实例
- 追求快速开发，简化代码

**使用局部实例：**
- 需要多个独立缓存（不同配置、不同后端）
- 大型应用，模块化设计
- 需要严格的依赖管理
- 编写单元测试（避免全局状态）

**混合使用：**
```go
// 全局单例用于应用级缓存
appCache := lightcache.GetLightCache()
appCache.Set("app:config", config)

// 局部实例用于模块专用缓存
func NewUserService() *UserService {
    // 用户模块的独立缓存（5分钟过期）
    userCache := memory.New(common.Config{
        DefaultExpiration: 5 * time.Minute,
        CleanupInterval:   10 * time.Minute,
    })
    
    return &UserService{
        cache: userCache,
    }
}
```

---

## 核心概念

### ICache 接口
统一的缓存接口，支持两种后端实现：
- **Memory Backend**：基于 `patrickmn/go-cache` 的内存缓存
- **Redis Backend**：基于 `go-redis/v9` 的 Redis 缓存

### 两种数据类型
1. **String**：简单键值对
2. **Hash**：键 → 字段 → 值（类似 Redis Hash）

### 返回值约定
- 所有方法返回 `bool` 表示成功/失败（不返回 `error`）
- 读取方法：返回 `(value, bool)` 或 `(count, bool)`
- `false` 表示键/字段不存在或操作失败

---

## 快速开始

### 1. 使用全局单例（最常用）

```go
import "github.com/shacoqian/go-lightcache"

// 获取默认内存缓存实例（自动初始化）
c := lightcache.GetLightCache()

// String 操作
c.Set("name", "Alice")                              // bool
c.SetEx("token", "abc123", 1*time.Hour)            // bool, 1小时后过期
val, ok := c.Get("name")                           // (interface{}, bool)

// 类型安全读取（推荐）
name, ok := lightcache.GetAs[string](c, "name")    // (*string, bool)
if ok && name != nil {
    fmt.Println(*name)  // "Alice"
}

count, ok := lightcache.GetAs[int](c, "count")     // (*int, bool)
user, ok := lightcache.GetAs[User](c, "user:1")    // (*User, bool)
```

---

### 方式二：局部实例缓存

```go
import (
    "github.com/shacoqian/go-lightcache"
    "github.com/shacoqian/go-lightcache/memory"
    "github.com/shacoqian/go-lightcache/common"
)

// 方式 1：使用默认配置
c := lightcache.NewDefault()  // 返回 lightcache.ICache

// 方式 2：使用自定义配置
c := memory.New(common.Config{
    DefaultExpiration: 30 * time.Minute,
    CleanupInterval:   time.Hour,
})

// 使用方式与全局单例完全相同
c.Set("name", "Bob")
c.SetEx("token", "xyz", 1*time.Hour)

// 类型安全读取
name, ok := lightcache.GetAs[string](c, "name")

// 使用完毕后可以关闭
defer c.Close()
```

---

### Hash 操作（两种方式通用）

```go
c := lightcache.GetLightCache()

// 设置 Hash 字段
c.HSet("user:1", "name", "Alice")                  // bool
c.HSet("user:1", "age", 30)                        // bool
c.HSetEx("user:1", "session", "xyz", 30*time.Minute) // bool, 30分钟后过期

// 读取 Hash 字段
name, ok := c.HGet("user:1", "name")               // (interface{}, bool)
all, ok := c.HGetAll("user:1")                     // (map[string]interface{}, bool)

// 类型安全读取（推荐）
age, ok := lightcache.HGetAs[int](c, "user:1", "age")  // (*int, bool)
if ok && age != nil {
    fmt.Println(*age)  // 30
}

// 其他操作
exists := c.HExists("user:1", "name")              // bool
length := c.HLen("user:1")                         // int (字段数量)
deleted, ok := c.HDel("user:1", "session", "temp") // (int, bool) 删除的字段数
```

### 通用操作（两种方式通用）

```go
// 检查键是否存在（String 或 Hash）
exists := c.Exists("user:1")                       // bool

// 删除键（同时删除所有关联 Hash 字段）
deleted := c.Del("user:1", "user:2", "token")      // int (删除的键数量)

// 清空所有缓存
c.Clear()                                          // void

// 关闭并释放资源
c.Close()                                          // void
```

---

## 完整 API 参考

### String 操作
```go
Set(key string, value interface{}) bool
SetEx(key string, value interface{}, expiration time.Duration) bool
Get(key string) (interface{}, bool)
```

### Hash 操作
```go
HSet(key, field string, value interface{}) bool
HSetEx(key, field string, value interface{}, expiration time.Duration) bool
HGet(key, field string) (interface{}, bool)
HGetAll(key string) (map[string]interface{}, bool)
HDel(key string, fields ...string) (int, bool)
HExists(key, field string) bool
HLen(key string) int
```

### 通用操作
```go
Del(keys ...string) int
Exists(key string) bool
Clear()
Close()
```

### 类型安全辅助函数
```go
// 定义在根包 lightcache 中
GetAs[T](c ICache, key string) (*T, bool)
HGetAs[T](c ICache, key, field string) (*T, bool)
```

**类型转换规则（自动处理）：**
1. 尝试指针类型断言：`value.(*T)`
2. 尝试直接类型断言：`value.(T)`
3. 数字类型特殊处理：从 `json.Number` 或 `float64` 转换为 `int/uint/float` 系列
4. 所有失败返回 `nil, false`

---

## 后端切换

### 全局单例切换到 Redis

```go
import (
    "github.com/shacoqian/go-lightcache"
    lcredis "github.com/shacoqian/go-lightcache/redis"
    "github.com/redis/go-redis/v9"
)

// 1. 创建 Redis 客户端
client := redis.NewClient(&redis.Options{
    Addr:     "localhost:6379",
    Password: "",
    DB:       0,
})

// 2. 创建 Redis 缓存实例
rc := lcredis.New(client)

// 3. 替换全局单例（所有后续 GetLightCache() 返回 Redis 实例）
lightcache.SetLightCache(rc)

// 4. 使用（API 不变）
c := lightcache.GetLightCache()  // 现在返回 Redis 实例
c.Set("key", "value")            // 数据存储在 Redis
```

### 局部实例使用 Redis

```go
import (
    "github.com/shacoqian/go-lightcache"
    lcredis "github.com/shacoqian/go-lightcache/redis"
    "github.com/redis/go-redis/v9"
)

// 创建独立的 Redis 缓存实例
client := redis.NewClient(&redis.Options{
    Addr: "localhost:6379",
})
redisCache := lcredis.New(client)

// 直接使用局部实例
redisCache.Set("key", "value")
val, ok := redisCache.Get("key")

// 或者作为参数传递
func processData(cache lightcache.ICache) {
    cache.Set("processed", true)
}
processData(redisCache)
```

---

## 使用示例

### 示例 1：全局单例 - 基本 String 操作

```go
import (
    "fmt"
    "time"
    "github.com/shacoqian/go-lightcache"
)

func main() {
    // 使用全局单例
    c := lightcache.GetLightCache()
    
    // 存储永久键值
    c.Set("app:config", map[string]interface{}{
        "version": "1.0.0",
        "debug":   true,
    })
    
    // 存储临时令牌（1小时后过期）
    c.SetEx("user:token:abc123", "user_id_456", 1*time.Hour)
    
    // 读取
    if config, ok := c.Get("app:config"); ok {
        fmt.Printf("Config: %+v\n", config)
    }
    
    // 类型安全读取
    type Config struct {
        Version string `json:"version"`
        Debug   bool   `json:"debug"`
    }
    cfg, ok := lightcache.GetAs[Config](c, "app:config")
    if ok && cfg != nil {
        fmt.Printf("Version: %s, Debug: %v\n", cfg.Version, cfg.Debug)
    }
}
```

### 示例 2：局部实例 - 模块专用缓存

```go
import (
    "github.com/shacoqian/go-lightcache"
    "github.com/shacoqian/go-lightcache/memory"
    "github.com/shacoqian/go-lightcache/common"
)

// UserService 用户服务，带独立缓存
type UserService struct {
    cache lightcache.ICache
}

// NewUserService 创建用户服务（带专用缓存）
func NewUserService() *UserService {
    // 创建模块专用的缓存实例
    userCache := memory.New(common.Config{
        DefaultExpiration: 10 * time.Minute,
        CleanupInterval:   20 * time.Minute,
    })
    
    return &UserService{
        cache: userCache,
    }
}

// GetUser 从缓存或数据库获取用户
func (s *UserService) GetUser(userID int) (*User, error) {
    key := fmt.Sprintf("user:%d", userID)
    
    // 尝试从模块缓存读取
    user, ok := lightcache.GetAs[User](s.cache, key)
    if ok && user != nil {
        return user, nil
    }
    
    // 缓存未命中，从数据库查询
    user, err := db.QueryUser(userID)
    if err != nil {
        return nil, err
    }
    
    // 存入模块缓存
    s.cache.SetEx(key, user, 10*time.Minute)
    return user, nil
}

// Close 关闭服务时清理缓存
func (s *UserService) Close() {
    s.cache.Close()
}
```

### 示例 3：全局单例 - Hash 操作（用户会话）

```go
func storeUserSession(userID string) {
    // 使用全局单例存储会话
    c := lightcache.GetLightCache()
    key := "session:" + userID
    
    // 存储会话信息
    c.HSet(key, "username", "alice")
    c.HSet(key, "login_time", time.Now().Unix())
    c.HSetEx(key, "temp_token", "xyz789", 15*time.Minute)  // 临时令牌15分钟过期
    
    // 读取所有会话数据
    session, ok := c.HGetAll(key)
    if ok {
        fmt.Printf("Session: %+v\n", session)
    }
    
    // 类型安全读取单个字段
    loginTime, ok := lightcache.HGetAs[int64](c, key, "login_time")
    if ok && loginTime != nil {
        fmt.Printf("Login time: %d\n", *loginTime)
    }
    
    // 检查临时令牌是否存在
    if c.HExists(key, "temp_token") {
        fmt.Println("Temp token is still valid")
    }
    
    // 清理过期字段
    c.HDel(key, "temp_token")
}
```

### 示例 4：局部实例 - 多个独立缓存

```go
import (
    "github.com/shacoqian/go-lightcache"
    "github.com/shacoqian/go-lightcache/memory"
    "github.com/shacoqian/go-lightcache/common"
)

// 应用中使用多个独立的缓存实例
type Application struct {
    sessionCache lightcache.ICache  // 会话缓存（短期）
    dataCache    lightcache.ICache  // 数据缓存（长期）
    tempCache    lightcache.ICache  // 临时缓存（超短期）
}

func NewApplication() *Application {
    return &Application{
        // 会话缓存：30分钟过期
        sessionCache: memory.New(common.Config{
            DefaultExpiration: 30 * time.Minute,
            CleanupInterval:   time.Hour,
        }),
        
        // 数据缓存：2小时过期
        dataCache: memory.New(common.Config{
            DefaultExpiration: 2 * time.Hour,
            CleanupInterval:   4 * time.Hour,
        }),
        
        // 临时缓存：5分钟过期
        tempCache: memory.New(common.Config{
            DefaultExpiration: 5 * time.Minute,
            CleanupInterval:   10 * time.Minute,
        }),
    }
}

func (app *Application) HandleRequest(sessionID, userID string) {
    // 使用不同的缓存实例存储不同类型的数据
    
    // 会话信息存入会话缓存
    app.sessionCache.Set("session:"+sessionID, map[string]interface{}{
        "user_id": userID,
        "login_at": time.Now(),
    })
    
    // 用户数据存入数据缓存
    app.dataCache.Set("user:"+userID, userData)
    
    // 临时验证码存入临时缓存
    app.tempCache.SetEx("verify:"+sessionID, "123456", 5*time.Minute)
}

func (app *Application) Close() {
    app.sessionCache.Close()
    app.dataCache.Close()
    app.tempCache.Close()
}
```

### 示例 5：批量操作

```go
func batchOperations() {
    c := lightcache.GetLightCache()
    
    // 批量设置
    users := []string{"user:1", "user:2", "user:3"}
    for _, userKey := range users {
        c.HSet(userKey, "status", "active")
        c.HSet(userKey, "created_at", time.Now().Unix())
    }
    
    // 批量检查
    for _, userKey := range users {
        if c.Exists(userKey) {
            length := c.HLen(userKey)
            fmt.Printf("%s has %d fields\n", userKey, length)
        }
    }
    
    // 批量删除
    deleted := c.Del(users...)
    fmt.Printf("Deleted %d keys\n", deleted)
}
```

### 示例 6：Redis 后端使用（全局单例）

```go
import (
    "github.com/shacoqian/go-lightcache"
    lcredis "github.com/shacoqian/go-lightcache/redis"
    "github.com/redis/go-redis/v9"
)

func initRedisCache() {
    // 创建 Redis 客户端
    client := redis.NewClient(&redis.Options{
        Addr:         "localhost:6379",
        Password:     "",
        DB:           0,
        DialTimeout:  5 * time.Second,
        ReadTimeout:  3 * time.Second,
        WriteTimeout: 3 * time.Second,
    })
    
    // 测试连接
    if err := client.Ping(context.Background()).Err(); err != nil {
        panic(err)
    }
    
    // 创建 Redis 缓存实例
    rc := lcredis.New(client)
    
    // 替换全局单例
    lightcache.SetLightCache(rc)
    
    // 使用（API 完全相同）
    c := lightcache.GetLightCache()
    c.Set("redis:test", "Hello Redis!")
    
    val, ok := c.Get("redis:test")
    if ok {
        fmt.Printf("Value from Redis: %v\n", val)
    }
}
```

---

## 注意事项

### 1. TTL 过期时间
- 最小精度：**1ms**
- `expiration <= 0` 表示永不过期
- `expiration < 1ms` 会被强制调整为 `1ms`

### 2. Hash 字段过期
- **字段级别过期**：每个 Hash 字段独立设置 TTL
- 不是整个 Hash 一起过期

### 3. 类型转换
- `GetAs[T]` 和 `HGetAs[T]` 返回指针 `*T`，需要检查 `nil`
- 数字类型自动转换（`json.Number` / `float64` → `int/uint/float` 系列）

### 4. 并发安全
- 所有 ICache 方法都是并发安全的
- 可以在多个 goroutine 中同时调用

### 5. 内存 vs Redis
| 特性 | 内存后端 | Redis 后端 |
|------|---------|-----------|
| 性能 | 最快（无网络开销） | 网络 RTT |
| 持久化 | 无（进程内存） | 支持 |
| 数据共享 | 单进程 | 多进程/多实例 |
| Hash 键格式 | `h\x00key\x00field` | `h\x00key\x00field` |
| 序列化 | 直接存储 Go 对象 | JSON 序列化 |

### 6. 切换后端注意
- 数据不会自动迁移
- Hash 键格式一致（都使用 `h\x00key\x00field`）
- 需要重新填充数据

---

## 常见用法模式

### 1. 缓存数据库查询结果

```go
type User struct {
    ID   int    `json:"id"`
    Name string `json:"name"`
}

func getUser(userID int) (*User, error) {
    c := lightcache.GetLightCache()
    key := fmt.Sprintf("user:%d", userID)
    
    // 尝试从缓存读取
    user, ok := lightcache.GetAs[User](c, key)
    if ok && user != nil {
        return user, nil
    }
    
    // 缓存未命中，从数据库查询
    user, err := db.QueryUser(userID)
    if err != nil {
        return nil, err
    }
    
    // 存入缓存（5分钟）
    c.SetEx(key, user, 5*time.Minute)
    return user, nil
}
```

### 2. 分布式锁（Redis 后端）

```go
func acquireLock(resource string, ttl time.Duration) bool {
    c := lightcache.GetLightCache()
    lockKey := "lock:" + resource
    
    // 尝试设置锁（如果键不存在）
    if !c.Exists(lockKey) {
        return c.SetEx(lockKey, "locked", ttl)
    }
    return false
}

func releaseLock(resource string) {
    c := lightcache.GetLightCache()
    c.Del("lock:" + resource)
}
```

### 3. 计数器（带过期）

```go
func incrementCounter(key string, ttl time.Duration) int {
    c := lightcache.GetLightCache()
    
    // 读取当前值
    count, ok := lightcache.GetAs[int](c, key)
    if !ok || count == nil {
        c.SetEx(key, 1, ttl)
        return 1
    }
    
    // 递增
    newCount := *count + 1
    c.SetEx(key, newCount, ttl)
    return newCount
}
```

### 4. 用户会话存储

```go
func saveSession(sessionID string, data map[string]interface{}, ttl time.Duration) {
    c := lightcache.GetLightCache()
    key := "session:" + sessionID
    
    // 存储所有会话字段
    for field, value := range data {
        c.HSetEx(key, field, value, ttl)
    }
}

func getSession(sessionID string) (map[string]interface{}, bool) {
    c := lightcache.GetLightCache()
    key := "session:" + sessionID
    return c.HGetAll(key)
}

func updateSessionField(sessionID, field string, value interface{}, ttl time.Duration) {
    c := lightcache.GetLightCache()
    key := "session:" + sessionID
    c.HSetEx(key, field, value, ttl)
}
```

---

## 测试建议

### 测试最佳实践

**推荐：使用局部实例测试**
```go
import (
    "testing"
    "github.com/shacoqian/go-lightcache/memory"
    "github.com/shacoqian/go-lightcache/common"
)

func TestUserService(t *testing.T) {
    // 为测试创建独立的缓存实例（天然隔离）
    testCache := memory.New(common.Config{
        DefaultExpiration: 5 * time.Minute,
        CleanupInterval:   10 * time.Minute,
    })
    defer testCache.Close()
    
    // 将缓存注入到服务中
    service := NewUserService()
    service.cache = testCache  // 依赖注入
    
    // 测试逻辑
    testCache.Set("user:1", User{ID: 1, Name: "Test"})
    user, err := service.GetUser(1)
    if err != nil || user.Name != "Test" {
        t.Fatal("Test failed")
    }
}

// 并发测试（多个 goroutine，独立缓存）
func TestConcurrent(t *testing.T) {
    c := memory.NewDefault()
    defer c.Close()
    
    var wg sync.WaitGroup
    for i := 0; i < 100; i++ {
        wg.Add(1)
        go func(id int) {
            defer wg.Done()
            key := fmt.Sprintf("key:%d", id)
            c.Set(key, id)
            val, ok := c.Get(key)
            if !ok || val != id {
                t.Errorf("Failed for %s", key)
            }
        }(i)
    }
    wg.Wait()
}
```

**可选：测试全局单例（需要小心）**
```go
func TestWithGlobalCache(t *testing.T) {
    // 重置全局单例（测试前）
    lightcache.Reset()
    defer lightcache.Reset()  // 测试后清理
    
    c := lightcache.GetLightCache()
    c.Set("test", "value")
    
    val, ok := c.Get("test")
    if !ok || val != "value" {
        t.Fatal("Cache not working")
    }
}
```

⚠️ **注意：** 全局单例测试可能有竞态风险，推荐优先使用局部实例测试。

---

## 总结

**两种使用方式选择：**
- 🔹 **全局单例**：小型应用、快速开发、全局共享数据
- 🔹 **局部实例**：大型应用、模块化设计、多个独立缓存、测试隔离

**推荐实践：**
1. 根据应用规模选择使用方式（全局单例 vs 局部实例）
2. 使用 `GetAs[T]` / `HGetAs[T]` 获得类型安全
3. 为临时数据设置合理的 TTL
4. 开发/测试用内存后端，生产用 Redis 后端
5. 检查返回的 `bool` 值判断操作是否成功
6. 测试时优先使用局部实例（避免全局状态干扰）

**使用场景：**
- ✅ 缓存 HTTP 响应、数据库查询结果
- ✅ 存储临时会话、令牌、验证码
- ✅ 分布式锁、计数器、限流
- ✅ 配置热加载、功能开关
- ✅ 模块内部专用缓存（使用局部实例）

**性能提示：**
- 内存后端：String 操作 O(1)，Hash 操作 O(1)~O(N)
- Redis 后端：每次操作有网络 RTT，使用 Pipeline 批量操作更高效
- `HGetAll` / `HLen` 在大 Hash 上性能开销较大

**并发安全：**
- 所有方法都是并发安全的，可放心在多 goroutine 中使用
- 内部使用 `sync.RWMutex` 保护共享状态

---

## 包导入路径

```go
import (
    "github.com/shacoqian/go-lightcache"           // 根包（单例、类型转换、ICache）
    "github.com/shacoqian/go-lightcache/memory"    // 内存实现
    "github.com/shacoqian/go-lightcache/redis"     // Redis 实现
    "github.com/shacoqian/go-lightcache/common"    // 配置
)
```

---

## 版本信息

- 模块名：`go-lightcache`
- 依赖：
    - `github.com/patrickmn/go-cache` v2.1.0
    - `github.com/redis/go-redis/v9` v9.17.3
    - `github.com/stretchr/testify` v1.11.1 (测试)
