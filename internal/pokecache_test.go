package pokecache

import (
	"bytes"
	"testing"
	"time"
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
			cache := NewCache(time.Second)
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
			cache := NewCache(time.Second)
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

func TestCacheFreshEntriesStayAndOldEntriesRemoved(t *testing.T) {
	cases := []struct {
		name       string
		key        string
		val        []byte
		getKey     string
		expectStay bool
		interval   time.Duration
		sleep      time.Duration
		expectVal  []byte
	}{
		{
			name:       "stay",
			key:        "pikachu",
			val:        []byte(`{"name":"pikachu"}`),
			getKey:     "pikachu",
			expectStay: true,
			interval:   time.Second,
			sleep:      0,
			expectVal:  []byte(`{"name":"pikachu"}`),
		},
		{
			name:       "removed",
			key:        "bulbasaur",
			val:        []byte("bulbasaur"),
			getKey:     "bulbasaur",
			expectStay: false,
			interval:   1 * time.Second,
			sleep:      3 * time.Second,
		},
		// add more cases here
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			cache := NewCache(tc.interval)
			cache.Add(tc.key, tc.val)
			time.Sleep(tc.sleep)

			got, ok := cache.Get(tc.getKey)
			if ok != tc.expectStay {
				t.Fatalf("found = %v, want %v", ok, tc.expectStay)
			}
			if ok && !bytes.Equal(got, tc.expectVal) {
				t.Fatalf("val = %q, want %q", got, tc.expectVal)
			}
		})
	}
}
