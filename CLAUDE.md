# CLAUDE.md

This file provides context about the go-lightcache project for Claude AI assistants.

## Project Overview

go-lightcache is a lightweight Go caching library with a unified `ICache` interface supporting memory and Redis backends. Package name is `lightcache` (module name `go-lightcache`).

**Key Features:**
- Unified interface for memory and Redis backends (seamless switching)
- String and Hash data types (Redis-style API)
- TTL expiration support (minimum 1ms precision)
- Type-safe generic getters (`GetAs[T]`, `HGetAs[T]`)
- Global singleton pattern with thread-safe lazy initialization
- Concurrent-safe operations

## Quick Start Guide (For Users)

### Installation
```bash
go get go-lightcache
```

### Basic Usage - Global Singleton
```go
import "go-lightcache"

// Get default memory cache instance (auto-initialized)
c := lightcache.GetLightCache()

// String operations
c.Set("name", "Alice")                              // returns bool (true on success)
c.SetEx("token", "abc123", 1*time.Hour)            // expires in 1 hour
val, ok := c.Get("name")                           // val=interface{}, ok=bool

// Type-safe reads
name, ok := lightcache.GetAs[string](c, "name")    // returns (*string, bool)
if ok && name != nil {
    fmt.Println(*name)
}

// Hash operations
c.HSet("user:1", "name", "Alice")
c.HSet("user:1", "age", 30)
c.HSetEx("user:1", "session", "xyz", 30*time.Minute)

age, ok := c.HGet("user:1", "age")                 // returns (interface{}, bool)
all, ok := c.HGetAll("user:1")                     // returns (map[string]interface{}, bool)
deleted, ok := c.HDel("user:1", "session")         // returns (int, bool)

// Type-safe hash reads
ageInt, ok := lightcache.HGetAs[int](c, "user:1", "age")

// Common operations
exists := c.Exists("user:1")                       // bool
deleted := c.Del("user:1", "user:2")               // int (count)
c.Clear()                                          // void
```

### Custom Configuration
```go
import (
    "go-lightcache/memory"
    "go-lightcache/common"
    "time"
)

// Create custom memory cache
c := memory.New(common.Config{
    DefaultExpiration: 30 * time.Minute,
    CleanupInterval:   time.Hour,
})
```

### Using Redis Backend
```go
import (
    "go-lightcache"
    lcredis "go-lightcache/redis"
    "github.com/redis/go-redis/v9"
)

// Create Redis client
client := redis.NewClient(&redis.Options{
    Addr: "localhost:6379",
})

// Create Redis cache instance
rc := lcredis.New(client)

// Replace global singleton (all GetLightCache() calls will return Redis instance)
lightcache.SetLightCache(rc)
```

### Complete API Reference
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

// Generic type-safe helpers
GetAs[T](c ICache, key string) (*T, bool)
HGetAs[T](c ICache, key, field string) (*T, bool)
```

## Architecture

```
go-lightcache/
├── cache/
│   └── icache.go          # ICache interface (9 String/Hash methods + 4 common methods)
├── common/
│   ├── config.go          # Config struct (DefaultExpiration, CleanupInterval)
│   └── errors.go          # Sentinel errors (ErrKeyNotFound, ErrFieldNotFound, ErrTypeAssertion)
├── memory/
│   ├── lightcache.go      # Memory implementation (patrickmn/go-cache + hashIndex)
│   └── lightcache_test.go # Memory backend tests
├── redis/
│   └── redis_cache.go     # Redis implementation (go-redis/v9 + JSON serialization)
├── lightcache.go          # Root package: NewDefault() → memory.NewDefault()
├── instance.go            # Global singleton: GetLightCache(), SetLightCache(), Reset()
├── util.go                # Generic helpers: GetAs[T], HGetAs[T], convertNumber[T]
├── instance_test.go       # Singleton tests
├── util_test.go           # Generic helper tests
├── go.mod
└── go.sum
```

## ICache Interface Contract

**Return Values:**
- All methods return `bool` (success/failure) instead of `error`
- `Get` / `HGet` / `HGetAll`: return `false` if key/field not found
- `Del` / `HDel`: return deleted count + bool success flag
- `HLen` / `Exists` / `HExists`: return count/bool directly

**API Groups:**
1. **String**: `Set`, `SetEx`, `Get`
2. **Hash**: `HSet`, `HSetEx`, `HGet`, `HGetAll`, `HDel`, `HExists`, `HLen`
3. **Common**: `Del`, `Exists`, `Clear`, `Close`

## Key Design Decisions

### 1. Hash Storage (Memory Backend)
**Implementation:**
- Hash fields stored as flat keys in go-cache: `"h\x00{key}\x00{field}"` (null byte separator prevents collision)
- Separate `hashIndex map[string]map[string]struct{}` tracks field membership, protected by `sync.RWMutex`
- Avoids O(N) full-cache scans for `HGetAll` / `HLen` / `Exists`

**Lazy Cleanup:**
- When hash fields expire in go-cache, hashIndex is cleaned during read operations (`HGet`, `HGetAll`, `HLen`, `HExists`, `Exists`)
- No background goroutine needed (go-cache handles expiration internally)

**Concurrency:**
- `hashIndex` protected by `sync.RWMutex` (read-heavy workload optimization)
- go-cache itself is thread-safe

### 2. Hash Storage (Redis Backend)
**Implementation:**
- Hash fields stored as independent Redis keys: `"h:{key}:{field}"` (colon separator)
- Each field has its own TTL (native Redis per-key expiration)
- Uses `SCAN` (not `KEYS *`) for pattern matching to avoid blocking

**Serialization:**
- All values JSON-serialized before storage
- Reads use `json.Decoder.UseNumber()` to preserve numeric precision (avoids float64 precision loss)

**Del() Fix (2026-02-15):**
- Previously: only counted String key deletions, ignored Hash field deletions
- Now: iterates each key, accumulates String + Hash field deletion counts

### 3. Type Conversion (util.go)
**Conversion Chain:**
```go
GetAs[T](c, key) / HGetAs[T](c, key, field):
  1. Try pointer type assertion: value.(*T)
  2. Try direct type assertion: value.(T)
  3. Try convertNumber[T](value) for json.Number/float64 → int/uint/float types
  4. Return nil, false if all fail
```

**convertNumber[T] Logic:**
- Input types: `json.Number` or `float64`
- Output types: int/int8/.../int64, uint/uint8/.../uint64, float32/float64
- Uses `reflect` for generic numeric conversion
- Handles overflow/underflow (returns false on failure)

### 4. Singleton Pattern (instance.go)
**Thread-Safety (Fixed 2026-02-15):**
```go
var (
    instance cache.ICache
    once     sync.Once
    mu       sync.RWMutex  // NEW: protects instance read/write
)

GetLightCache():
    once.Do(func() { instance = NewDefault() })
    mu.RLock(); defer mu.RUnlock()  // NEW: read lock
    return instance

SetLightCache(c):
    once.Do(func() {})  // Prevent GetLightCache from overwriting
    mu.Lock(); instance = c; mu.Unlock()  // NEW: write lock
```

**Reset() for Testing:**
- NOT thread-safe (documented)
- Calls `instance.Close()` before resetting
- Resets `once` to allow re-initialization

## Dependencies

**Direct:**
- `github.com/patrickmn/go-cache` v2.1.0 - in-memory cache with expiration
- `github.com/redis/go-redis/v9` v9.17.3 - Redis client library
- `github.com/stretchr/testify` v1.11.1 - test assertions (require/assert)

**Indirect:**
- `github.com/cespare/xxhash/v2` v2.3.0 - Redis hash function
- `github.com/dgryski/go-rendezvous` v0.0.0-20200823014737-9f7001d12a5f - Redis consistent hashing

## Build & Test

```bash
# Test memory implementation only (no Redis required)
go test ./memory/ ./. -v

# Test all including Redis (requires Redis on localhost:6379)
go test ./... -v

# Race condition detection (recommended)
go test ./... -race -v

# Specific test
go test ./memory/ -run TestHGetAll -v
```

## Common Modification Patterns

### Adding a New ICache Method
1. Add method signature to `cache/icache.go` (ICache interface)
2. Implement in `memory/lightcache.go`:
   - For Hash operations, update `hashIndex` if needed
   - Use `c.hashKey(key, field)` for hash field keys
3. Implement in `redis/redis_cache.go`:
   - Use `r.hashKey(key, field)` for hash fields
   - Remember to JSON-marshal/unmarshal values
4. Add tests in `memory/lightcache_test.go`

### Adding a Convenience Type Getter
```go
// In util.go:
func GetString(c cache.ICache, key string) (string, bool) {
    result, ok := GetAs[string](c, key)
    if !ok || result == nil {
        return "", false
    }
    return *result, true
}

// In util_test.go:
func TestGetString(t *testing.T) { ... }
```

### Modifying Hash Key Format
**Memory backend** (`memory/lightcache.go`):
```go
func (c *lightCache) hashKey(key, field string) string {
    return "h\x00" + key + "\x00" + field  // Uses \x00 separator
}
```

**Redis backend** (`redis/redis_cache.go`):
```go
func (r *redisCache) hashKey(key, field string) string {
    return fmt.Sprintf("h:%s:%s", key, field)  // Uses : separator
}
```
⚠️ These are independent—memory and Redis use different formats.

## Code Conventions

- **Package names**: `lightcache` (root), `cache`, `common`, `memory`, `redis`
- **Error handling**: Sentinel errors from `common/errors.go` (not used in ICache interface, but available for util functions)
- **Testing**: Use `testify/assert` or `testify/require`, co-locate test files (`_test.go`)
- **Concurrency**: All ICache methods are thread-safe; always protect shared state with mutexes
- **Return values**: ICache uses `bool` for success/failure (not `error`); util functions may return values with `bool` ok flag

## Recent Bug Fixes (2026-02-15)

1. **instance.go - Data race fix**: Added `sync.RWMutex` to protect `instance` variable in `GetLightCache()` / `SetLightCache()`
2. **redis_cache.go - Del() count fix**: Now correctly accumulates deleted count for both String keys and Hash fields (previously only returned String key deletion count)

## Performance Considerations

- **Memory backend**: O(1) for Get/Set/HGet/HSet, O(N) for HGetAll/HLen (where N = field count)
- **Redis backend**: Network RTT per operation, SCAN operations may take multiple round-trips
- **hashIndex overhead**: Small memory overhead (~24 bytes per hash field) but eliminates full-cache scans
- **JSON serialization**: CPU overhead for Redis backend, use memory backend for hot paths if possible
