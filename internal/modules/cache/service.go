package cache

import "sync"

type CacheService[T any] struct {
	CachedData map[string]T
	Mx         sync.RWMutex
}

func NewCacheService[T any]() *CacheService[T] {
	return &CacheService[T]{
		CachedData: make(map[string]T),
		Mx:         sync.RWMutex{},
	}
}
