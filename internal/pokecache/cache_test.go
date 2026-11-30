package pokecache

import (
	"testing"
	"time"
)

func TestCacheAddGet(t *testing.T) {
	cache := NewCache(5 * time.Second)

	// Test adding and retrieving an entry
	cache.Add("key1", []byte("value1"))
	val, ok := cache.Get("key1")
	if !ok {
		t.Error("expected key1 to exist")
	}
	if string(val) != "value1" {
		t.Errorf("expected value1, got %s", string(val))
	}

	// Test missing key
	_, ok = cache.Get("nonexistent")
	if ok {
		t.Error("expected nonexistent key to not exist")
	}

	// Test replacing a value
	cache.Add("key1", []byte("value2"))
	val, ok = cache.Get("key1")
	if !ok {
		t.Error("expected key1 to exist after replace")
	}
	if string(val) != "value2" {
		t.Errorf("expected value2, got %s", string(val))
	}

	// Test different keys don't overwrite each other
	cache.Add("key2", []byte("value2"))
	val1, ok1 := cache.Get("key1")
	val2, ok2 := cache.Get("key2")
	if !ok1 || !ok2 {
		t.Error("both keys should exist")
	}
	if string(val1) != "value2" {
		t.Errorf("key1 should be value2, got %s", string(val1))
	}
	if string(val2) != "value2" {
		t.Errorf("key2 should be value2, got %s", string(val2))
	}
}

func TestCacheExpiration(t *testing.T) {
	interval := 50 * time.Millisecond
	cache := NewCache(interval)

	// Test fresh entry stays available
	cache.Add("fresh", []byte("value"))
	val, ok := cache.Get("fresh")
	if !ok {
		t.Error("fresh entry should exist")
	}
	if string(val) != "value" {
		t.Errorf("expected value, got %s", string(val))
	}

	// Wait for entry to expire and be reaped
	time.Sleep(interval * 3)

	_, ok = cache.Get("fresh")
	if ok {
		t.Error("expired entry should be removed")
	}
}

func TestCacheMultipleEntriesExpiration(t *testing.T) {
	interval := 50 * time.Millisecond
	cache := NewCache(interval)

	cache.Add("key1", []byte("value1"))
	cache.Add("key2", []byte("value2"))

	// Wait for entries to expire
	time.Sleep(interval * 3)

	_, ok1 := cache.Get("key1")
	_, ok2 := cache.Get("key2")
	if ok1 || ok2 {
		t.Error("both expired entries should be removed")
	}
}