package lightcache

import (
	"go-lightcache/cache"
	"go-lightcache/memory"
)

func NewDefault() cache.ICache {
	return memory.NewDefault()
}
