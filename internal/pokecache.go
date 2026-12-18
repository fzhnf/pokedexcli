// Package pokecache provides an in-memory cache for PokeAPI responses.
// It stores data so that future requests for that data can be served
// faster, avoiding duplicate network requests.
package pokecache

type Cache map[string][]byte

func NewCache() Cache {
	return Cache{}
}

func (cache Cache) Add(key string, val []byte) {
	cache[key] = val
}

func (cache Cache) Get(key string) ([]byte, bool) {
	val, ok := cache[key]
	return val, ok
}
