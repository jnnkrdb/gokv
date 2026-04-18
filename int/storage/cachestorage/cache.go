package cachestorage

import (
	"sync"
)

func New() *CacheKey {
	return newCacheKey("root")
}

func newCacheKey(name string) *CacheKey {
	return &CacheKey{
		mtx:     &sync.Mutex{},
		name:    name,
		subKeys: make(map[string]*CacheKey),
	}
}

// this is the typical interface to describe the structure

type CacheKey struct {
	mtx *sync.Mutex

	// name of the key
	name string

	// subKeys of this key
	subKeys map[string]*CacheKey

	// value of the key
	value string
}

// ------------------------------- key related methods

// return the name of this key
func (ck CacheKey) Name() string {
	return ck.name
}

// list the keys within this key
func (ck CacheKey) Keys() []string {
	ck.mtx.Lock()
	defer ck.mtx.Unlock()
	keys := make([]string, 0, len(ck.subKeys))
	for k := range ck.subKeys {
		keys = append(keys, k)
	}
	return keys
}

// get a specific key by name
func (ck CacheKey) Key(name string) *CacheKey {
	ck.mtx.Lock()
	defer ck.mtx.Unlock()
	return ck.subKeys[name]
}

// add a new key to this key
func (ck *CacheKey) Add(name string) *CacheKey {
	ck.mtx.Lock()
	defer ck.mtx.Unlock()
	newKey := newCacheKey(name)
	ck.subKeys[name] = newKey
	return newKey
}

// remove a lower key from this key
func (ck *CacheKey) Remove(name string) {
	ck.mtx.Lock()
	defer ck.mtx.Unlock()
	delete(ck.subKeys, name)
}

// clear all subkeys
func (ck *CacheKey) Clear() {
	ck.mtx.Lock()
	defer ck.mtx.Unlock()
	ck.subKeys = make(map[string]*CacheKey)
}

// ------------------------------- value related methods

// get the value of this key
func (ck CacheKey) Get() string {
	ck.mtx.Lock()
	defer ck.mtx.Unlock()
	return ck.value
}

// set a value for this key
func (ck *CacheKey) Set(value string) {
	ck.mtx.Lock()
	defer ck.mtx.Unlock()
	ck.value = value
}

// unset the value of this key
func (ck *CacheKey) Unset() {
	ck.mtx.Lock()
	defer ck.mtx.Unlock()
	ck.value = ""
}
