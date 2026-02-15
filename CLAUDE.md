# CLAUDE.md

This file is for Claude Code (claude.ai/claude-code) and provides context about the go-lightcache project.

## Project Overview

go-lightcache is a lightweight Go caching library with a unified `ICache` interface supporting memory and Redis backends. Package name is `lightcache` (module name `go-lightcache`).

## Architecture

```
cache/icache.go       - ICache interface (the contract, all backends implement this)
common/config.go      - Config struct (DefaultExpiration, CleanupInterval)
common/errors.go      - Sentinel errors (ErrKeyNotFound, ErrFieldNotFound, ErrTypeAssertion)
memory/lightcache.go  - In-memory implementation using patrickmn/go-cache + hashIndex
redis/redis_cache.go  - Redis implementation using go-redis/v9, JSON serialization
lightcache.go         - Root package entry: NewDefault() creates memory cache
instance.go           - Global singleton: GetLightCache(), SetLightCache(), Reset()
util.go               - Generic helpers: GetAs[T], HGetAs[T], convertNumber[T], convenience functions
```

## Key Design Decisions

### Hash Storage (memory backend)
- Hash fields are stored as flat keys in go-cache with format `"h\x00{key}\x00{field}"` (using `\x00` null byte separator to prevent key/field collision).
- A separate `hashIndex map[string]map[string]struct{}` tracks which fields belong to each hash key, protected by `sync.RWMutex`. This avoids O(N) full-cache scans for HGetAll/HLen/Exists/Del.
- When hash fields expire in go-cache, the hashIndex is lazily cleaned up during read operations (HGet, HGetAll, HLen, HExists, Exists).

### Hash Storage (Redis backend)
- Hash fields are stored as independent Redis keys with format `"h:{key}:{field}"` (colon separator, since Redis handles per-key TTL natively).
- Uses SCAN (not KEYS) for pattern matching to avoid blocking.
- Values are JSON-serialized; reads use `json.Decoder.UseNumber()` to preserve numeric precision.

### Type Conversion (util.go)
- `GetAs[T]` / `HGetAs[T]` try in order: pointer dereference `*T`, direct assertion `T`, then `convertNumber[T]` for `json.Number`/`float64` inputs.
- `convertNumber` handles int/int8/.../int64, uint/uint8/.../uint64, float32, float64 targets via `reflect`.

### Singleton (instance.go)
- `GetLightCache()` uses `sync.Once` for lazy init.
- `SetLightCache()` calls `once.Do(func(){})` first to prevent subsequent `GetLightCache()` from overwriting.
- `Reset()` is NOT thread-safe, intended for tests only.

## Build & Test

```bash
# Run all tests except redis (no external dependencies needed)
go test ./memory/ ./. -v

# Run all tests including redis (requires running Redis on localhost:6379)
go test ./... -v

# Run a specific test
go test ./memory/ -run TestHGetAll -v
```

## Dependencies

- `github.com/patrickmn/go-cache` v2.1.0 - in-memory cache with expiration (memory backend)
- `github.com/redis/go-redis/v9` v9.17.3 - Redis client (redis backend)
- `github.com/stretchr/testify` v1.11.1 - test assertions (test only)

## Common Modification Patterns

### Adding a new ICache method
1. Add method signature to `cache/icache.go` (ICache interface)
2. Implement in `memory/lightcache.go`
3. Implement in `redis/redis_cache.go`
4. Add tests in `memory/lightcache_test.go`

### Adding a new convenience type getter
1. Add `GetXxx` and `HGetXxx` functions in `util.go` (they delegate to `GetAs[T]` / `HGetAs[T]`)
2. Add tests in `util_test.go`

### Modifying hash key format
- Memory: change `hashKey()` in `memory/lightcache.go` (uses `\x00` separator)
- Redis: change `hashKey()` in `redis/redis_cache.go` (uses `:` separator)
- These are independent; memory and Redis use different formats

## Code Conventions

- Go package: `lightcache` (root), `cache`, `common`, `memory`, `redis`
- Errors: use sentinel errors from `common/errors.go`, wrap with `%w` for context
- Tests: use testify `assert`/`require`, test file next to source (`_test.go`)
- The `common` package alias in `util.go` is `error2` (historical, keep as-is)
- All ICache methods return `error` even if memory impl never fails (interface consistency)
