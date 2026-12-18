package pokecache

import (
	"bytes"
	"testing"
)

func TestCacheGet(t *testing.T) {
	cases := []struct {
		name        string
		key         string
		val         []byte
		getKey      string
		expectFound bool
		expectVal   []byte
	}{
		{
			name:        "found",
			key:         "pikachu",
			val:         []byte(`{"name":"pikachu"}`),
			getKey:      "pikachu",
			expectFound: true,
			expectVal:   []byte(`{"name":"pikachu"}`),
		},
		{
			name:        "missing",
			key:         "pikachu",
			val:         []byte("pika"),
			getKey:      "bulbasaur",
			expectFound: false,
		},
		// add more cases here
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			cache := NewCache()
			cache.Add(tc.key, tc.val)

			got, ok := cache.Get(tc.getKey)

			if ok != tc.expectFound {
				t.Fatalf("found = %v, want %v", ok, tc.expectFound)
			}
			if !bytes.Equal(got, tc.expectVal) {
				t.Fatalf("val = %q, want %q", got, tc.expectVal)
			}
		})
	}
}

func TestCacheAddOverwrites(t *testing.T) {
	cases := []struct {
		name     string
		key      string
		values   [][]byte
		expected []byte
	}{
		{
			name:     "overwrite",
			key:      "pikachu",
			values:   [][]byte{[]byte("first"), []byte("second")},
			expected: []byte("second"),
		},
		// add more cases here
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			cache := NewCache()
			for _, v := range tc.values {
				cache.Add(tc.key, v)
			}

			got, ok := cache.Get(tc.key)
			if !ok {
				t.Fatal("expected key to be present")
			}
			if !bytes.Equal(got, tc.expected) {
				t.Fatalf("val = %q, want %q", got, tc.expected)
			}
		})
	}
}
