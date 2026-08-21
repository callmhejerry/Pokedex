package pokecache

import (
	"testing"
	"time"
)

func TestCacheAddGet(t *testing.T) {
	cache := NewCache(5 * time.Second)

	key := "key1"
	val := []byte("Key 1")

	cache.Add(key, val)

	if cachedValue, ok := cache.Get(key); !ok {
		t.Errorf("Expected to find %s", key)
	} else {
		if string(cachedValue) != string(val) {
			t.Errorf("Expected cached value to equal value")
		}
	}
}

func TestReapLoop(t *testing.T) {
	interval := 5 * time.Second
	cache := NewCache(interval)

	key := "key1"
	value := []byte("Value1")

	cache.Add(key, value)

	time.Sleep(10 * time.Second)

	if _, ok := cache.Get(key); ok {
		t.Errorf("Expected cached value to be deleted after 10 seconds")
	}
}
