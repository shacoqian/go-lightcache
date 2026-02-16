# go-lightcache Usage Guide (For Claude AI)

Lightweight Go caching library supporting memory and Redis backends.

## Two Usage Patterns

### Pattern 1: Global Singleton

Share one cache instance across the entire application.

```go
import "github.com/shacoqian/go-lightcache"

// Get global singleton (auto-initialized)
c := lightcache.GetLightCache()

// Replace global instance
lightcache.SetLightCache(myCache)

// Reset (for testing)
lightcache.Reset()
```

### Pattern 2: Local Instance

Create independent cache instances. You can have multiple.

```go
import (
    "github.com/shacoqian/go-lightcache"
    "github.com/shacoqian/go-lightcache/memory"
    "github.com/shacoqian/go-lightcache/common"
    lcredis "github.com/shacoqian/go-lightcache/redis"
)

// Default config
c := lightcache.NewDefault()

// Custom config
c := memory.New(common.Config{
    DefaultExpiration: 30 * time.Minute,
    CleanupInterval:   time.Hour,
})

// Redis instance
client := redis.NewClient(&redis.Options{Addr: "localhost:6379"})
c := lcredis.New(client)
```

---

## Basic Operations

### String Operations

```go
// Set
c.Set("name", "Alice")                    // bool
c.SetEx("token", "abc", 1*time.Hour)      // bool

// Get
val, ok := c.Get("name")                  // (interface{}, bool)

// Type-safe get
name, ok := lightcache.GetAs[string](c, "name")  // (*string, bool)
age, ok := lightcache.GetAs[int](c, "age")       // (*int, bool)
```

### Hash Operations

```go
// Set
c.HSet("user:1", "name", "Alice")                    // bool
c.HSetEx("user:1", "token", "xyz", 30*time.Minute)   // bool

// Get
name, ok := c.HGet("user:1", "name")                 // (interface{}, bool)
all, ok := c.HGetAll("user:1")                       // (map[string]interface{}, bool)

// Type-safe get
age, ok := lightcache.HGetAs[int](c, "user:1", "age")  // (*int, bool)

// Other operations
exists := c.HExists("user:1", "name")     // bool
length := c.HLen("user:1")                // int
deleted, ok := c.HDel("user:1", "token")  // (int, bool)
```

### Common Operations

```go
exists := c.Exists("user:1")        // bool
deleted := c.Del("user:1", "user:2") // int
c.Clear()                           // void
c.Close()                           // void
```

---

## Complete API

```go
// String operations
Set(key string, value interface{}) bool
SetEx(key string, value interface{}, expiration time.Duration) bool
Get(key string) (interface{}, bool)

// Hash operations
HSet(key, field string, value interface{}) bool
HSetEx(key, field string, value interface{}, expiration time.Duration) bool
HGet(key, field string) (interface{}, bool)
HGetAll(key string) (map[string]interface{}, bool)
HDel(key string, fields ...string) (int, bool)
HExists(key, field string) bool
HLen(key string) int

// Common operations
Del(keys ...string) int
Exists(key string) bool
Clear()
Close()

// Type-safe helper functions
GetAs[T](c ICache, key string) (*T, bool)
HGetAs[T](c ICache, key, field string) (*T, bool)
```

---

## Using Redis Backend

### Global Singleton Pattern

```go
import (
    "github.com/shacoqian/go-lightcache"
    lcredis "github.com/shacoqian/go-lightcache/redis"
    "github.com/redis/go-redis/v9"
)

client := redis.NewClient(&redis.Options{Addr: "localhost:6379"})
rc := lcredis.New(client)
lightcache.SetLightCache(rc)

c := lightcache.GetLightCache()  // Returns Redis instance
```

### Local Instance Pattern

```go
client := redis.NewClient(&redis.Options{Addr: "localhost:6379"})
redisCache := lcredis.New(client)

redisCache.Set("key", "value")
val, ok := redisCache.Get("key")
```

---

## Code Examples

### Example 1: Global Singleton

```go
func main() {
    c := lightcache.GetLightCache()
    
    c.Set("config", map[string]interface{}{"version": "1.0"})
    c.SetEx("token", "abc", 1*time.Hour)
    
    config, ok := c.Get("config")
    if ok {
        fmt.Printf("Config: %+v\n", config)
    }
}
```

### Example 2: Local Instance - Module-Specific Cache

```go
type UserService struct {
    cache lightcache.ICache
}

func NewUserService() *UserService {
    return &UserService{
        cache: memory.New(common.Config{
            DefaultExpiration: 10 * time.Minute,
            CleanupInterval:   20 * time.Minute,
        }),
    }
}

func (s *UserService) GetUser(userID int) (*User, error) {
    key := fmt.Sprintf("user:%d", userID)
    
    user, ok := lightcache.GetAs[User](s.cache, key)
    if ok && user != nil {
        return user, nil
    }
    
    user, err := db.QueryUser(userID)
    if err != nil {
        return nil, err
    }
    
    s.cache.SetEx(key, user, 10*time.Minute)
    return user, nil
}
```

### Example 3: Multiple Independent Caches

```go
type Application struct {
    sessionCache lightcache.ICache
    dataCache    lightcache.ICache
}

func NewApplication() *Application {
    return &Application{
        sessionCache: memory.New(common.Config{
            DefaultExpiration: 30 * time.Minute,
            CleanupInterval:   time.Hour,
        }),
        dataCache: memory.New(common.Config{
            DefaultExpiration: 2 * time.Hour,
            CleanupInterval:   4 * time.Hour,
        }),
    }
}
```

---

## Import Paths

```go
import (
    "github.com/shacoqian/go-lightcache"           // Root package (singleton, type conversion, ICache)
    "github.com/shacoqian/go-lightcache/memory"    // Memory implementation
    "github.com/shacoqian/go-lightcache/redis"     // Redis implementation
    "github.com/shacoqian/go-lightcache/common"    // Config
)
```
