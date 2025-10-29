package pokecache

import (
	"time"
	"sync"
)

type Cache struct {
	Entries map[string]CacheEntry
	Mu *sync.Mutex
}

type CacheEntry struct{
	CreatedAt time.Time
	Val []byte
}

func (c Cache) Add(key string, val []byte) {
	newEntry := CacheEntry{}
	newEntry.CreatedAt = time.Now()
	newEntry.Val = val
	c.Entries[key] = newEntry
}

func (c Cache) Get(key string) ([]byte, bool) {
	entry, ok := c.Entries[key]
	if ok {
		return entry.Val, ok
	}
	return nil, ok
}


func (c Cache) reapLoop(interval time.Duration) {

	for {
		timer := time.NewTicker(interval)

	}


}

func NewCache(interval time.Duration) Cache {
	newCache := Cache{}
	return newCache
}


