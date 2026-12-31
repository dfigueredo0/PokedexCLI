package pokecache

import (
	"time"
	"testing"
)

func TestAddGet(t *testing.T) {
	const interval = 5 * time.Second
	cache := NewCache(interval)
	cache.Add("first", []byte("original"))
	cache.Add("second", []byte("other"))
	cache.Add("first", []byte("updated"))

	for _, tc := range []struct {
		key   string
		want  string
		found bool
	}{
		{key: "first", want: "updated", found: true},
		{key: "second", want: "other", found: true},
		{key: "missing", found: false},
	} {
		t.Run(tc.key, func(t *testing.T) {
			got, ok := cache.Get(tc.key)
			if ok != tc.found || string(got) != tc.want {
				t.Fatalf("Get(%q) = %q, %v; want %q, %v", tc.key, got, ok, tc.want, tc.found)
			}
			if !ok && got != nil {
				t.Fatal("missing key should return nil")
			}
		})
	}
}

func TestReapKeepsFreshEntries(t *testing.T) {
	const interval = 5 * time.Second
	cache := NewCache(interval)
	cache.Add("old", []byte("stale"))
	cache.Add("fresh", []byte("value"))

	now := time.Now()
	cache.mu.Lock()
	cache.cache["old"] = cacheEntry {
		createdAt: now.Add(-2 * interval),
		val: []byte("stale"),
	}
	cache.mu.Unlock()

	cache.reap(now, interval)

	if _, ok := cache.Get("old"); ok {
		t.Error("expected old entry to be removed")
	}

	if got, ok := cache.Get("fresh"); !ok || string(got) != "value" {
		t.Errorf("Get(fresh) = %q, %v; want %q, true", got, ok, "value")
	}
}

func TestReapLoopRemovesOldEntries(t *testing.T) {
	cache := NewCache(10 * time.Millisecond)
	cache.Add("key", []byte("value"))

	deadline := time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) {
		if _, ok := cache.Get("key"); !ok {
			return
		}
		time.Sleep(5 * time.Millisecond)
	}

	t.Fatal("expected entry to be removed by reapLoop")
}
