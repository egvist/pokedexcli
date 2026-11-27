package pokecache

import (
    "testing"
    "time"
)




func TestCacheReaping(t *testing.T) {
    interval := 20 * time.Millisecond
    cache := NewCache(interval)

    cache.Add("pikachu", []byte("electric"))

    _, ok := cache.Get("pikachu")
    if !ok {
        t.Fatal("expected fresh entry to exist")
    }

    time.Sleep(3 * interval)

    _, ok = cache.Get("pikachu")
    if ok {
        t.Fatal("expected expired entry to be removed")
    }
}