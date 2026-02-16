package lightcache

import (
	"github.com/shacoqian/go-lightcache/memory"
)

func NewDefault() ICache {
	return memory.NewDefault()
}
