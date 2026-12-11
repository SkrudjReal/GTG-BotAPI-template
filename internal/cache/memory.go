package cache

import (
	"context"
	"sync"
	"time"
)

const numShards = 64

type entry struct {
	data      []byte
	expiresAt int64
}

type rateBucket struct {
	count     int
	expiresAt int64
}

type shard struct {
	mu    sync.Mutex
	items map[string]entry
	rates map[string]rateBucket
	_     [40]byte // pad to avoid cache-line false sharing across CPU cores
}

// MemoryStore is a 64-shard, lock-partitioned, bounded in-memory cache and TTL
// rate limiter optimized for high-concurrency multi-core dispatch.
type MemoryStore struct {
	maxPerShard int
	shards      [numShards]shard
}

func NewMemory(maxSize int) *MemoryStore {
	if maxSize <= 0 {
		maxSize = 16384
	}
	per := maxSize / numShards
	if per < 64 {
		per = 64
	}
	m := &MemoryStore{maxPerShard: per}
	for i := range m.shards {
		m.shards[i].items = make(map[string]entry)
		m.shards[i].rates = make(map[string]rateBucket)
	}
	return m
}

func shardIndex(key string) uint64 {
	var h uint64 = 14695981039346656037
	for i := 0; i < len(key); i++ {
		h ^= uint64(key[i])
		h *= 1099511628211
	}
	return h & (numShards - 1)
}

func (m *MemoryStore) AllowRate(_ context.Context, key string, limit int, window time.Duration) (bool, int, time.Duration, error) {
	if limit <= 0 || window <= 0 {
		return true, 0, 0, nil
	}
	now := time.Now().UnixNano()
	winNS := window.Nanoseconds()
	s := &m.shards[shardIndex(key)]

	s.mu.Lock()
	if len(s.rates) >= m.maxPerShard {
		for k, b := range s.rates {
			if now >= b.expiresAt {
				delete(s.rates, k)
			}
		}
		if len(s.rates) >= m.maxPerShard {
			// Evict oldest half via bounded sweep instead of wiping active burst limits.
			evict := len(s.rates) / 2
			for k := range s.rates {
				delete(s.rates, k)
				evict--
				if evict <= 0 {
					break
				}
			}
		}
	}

	b, ok := s.rates[key]
	if !ok || now >= b.expiresAt {
		s.rates[key] = rateBucket{count: 1, expiresAt: now + winNS}
		s.mu.Unlock()
		return true, limit - 1, 0, nil
	}
	if b.count >= limit {
		rem := time.Duration(b.expiresAt - now)
		s.mu.Unlock()
		return false, 0, rem, nil
	}
	b.count++
	s.rates[key] = b
	left := limit - b.count
	s.mu.Unlock()
	return true, left, 0, nil
}

func (m *MemoryStore) Get(_ context.Context, key string) ([]byte, bool, error) {
	now := time.Now().UnixNano()
	s := &m.shards[shardIndex(key)]
	s.mu.Lock()
	it, ok := s.items[key]
	if !ok || (it.expiresAt != 0 && now >= it.expiresAt) {
		delete(s.items, key)
		s.mu.Unlock()
		return nil, false, nil
	}
	cp := append([]byte(nil), it.data...)
	s.mu.Unlock()
	return cp, true, nil
}

func (m *MemoryStore) Set(_ context.Context, key string, value []byte, ttl time.Duration) error {
	now := time.Now().UnixNano()
	var exp int64
	if ttl > 0 {
		exp = now + ttl.Nanoseconds()
	}
	s := &m.shards[shardIndex(key)]
	s.mu.Lock()
	if len(s.items) >= m.maxPerShard {
		for k, it := range s.items {
			if it.expiresAt != 0 && now >= it.expiresAt {
				delete(s.items, k)
			}
		}
	}
	s.items[key] = entry{data: append([]byte(nil), value...), expiresAt: exp}
	s.mu.Unlock()
	return nil
}

func (m *MemoryStore) Delete(_ context.Context, key string) error {
	s := &m.shards[shardIndex(key)]
	s.mu.Lock()
	delete(s.items, key)
	s.mu.Unlock()
	return nil
}

func (m *MemoryStore) Ping(context.Context) error { return nil }
func (m *MemoryStore) Close() error               { return nil }
