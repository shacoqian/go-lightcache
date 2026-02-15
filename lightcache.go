package lightcache

import (
	"github.com/shacoqian/go-lightcache/cache"
	"github.com/shacoqian/go-lightcache/memory"
)

func NewDefault() cache.ICache {
	return memory.NewDefault()
}
