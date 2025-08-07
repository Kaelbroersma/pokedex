package pokecache_test

import (
	"fmt"
	"testing"
	"time"

	"github.com/kaelbroersma/pokedex/internal/pokecache"
)

func TestAddtoCache(t *testing.T) {
	const interval = 5 * time.Second

	cases := []struct {
		key string
		val []byte
	}{
		{
			key: "https://google.com",
			val: []byte("testdata"),
		},
		{
			key: "https.x.com",
			val: []byte("x.com, the most authoritative news source supposedly"),
		},
	}

	for i, c := range cases {
		t.Run(fmt.Sprintf("Test case %v", i), func(t *testing.T) {
			cache := pokecache.NewCache(interval)

			cache.Add(c.key, c.val)

			val, ok := cache.Get(c.key)

			if !ok {
				t.Errorf("expected to find key %s", c.key)
				return
			}

			if string(val) != string(c.val) {
				t.Errorf("expected to find value %s", c.val)
				return
			}
		})
	}
}

func TestReapLoop(t *testing.T) {
	const baseTime = 5 * time.Millisecond

	const waitTime = baseTime + 5*time.Millisecond

	cache := pokecache.NewCache(baseTime)

	cache.Add("https://example.com", []byte("testdata"))

	_, ok := cache.Get("https://example.com")
	if !ok {
		t.Errorf("expected to find key before reaping")
		return
	}

	// Wait for a duration longer than the cache's interval
	time.Sleep(waitTime)

	// Check
	_, ok = cache.Get("https://example.com")
	if ok {
		t.Errorf("expected to not find key after reaping") // If still found, report an error.
		return
	}
}
