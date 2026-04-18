package storage

import (
	"fmt"
	"io"
)

// this is the typical interface to describe the structure of a bucket implementation
type Key interface {

	// ------------------------------- key related methods

	// Get the name of the bucket
	Name() string

	// List the keys within this bucket
	Keys() []string

	// Get a specific key by name
	Key(string) *Key

	// add a new key to this key
	Add(string) *Key

	// remove a lower key from this key
	Remove(string)

	// clear all subkeys
	Clear()

	// ------------------------------- value related methods

	// receive a specific key-value from a key
	Get() string

	// write a defined key-value into a given key
	Set(string)

	// delete the value
	Unset()
}

// Walk prints the key tree starting at k to the provided writer.
// Output format per line: [<key>:<value>] with nested keys prefixed by "--" per level.
func Walk(k Key, w io.Writer) {
	var walkFunc func(Key, int)
	walkFunc = func(cur Key, depth int) {
		if cur == nil {
			return
		}
		prefix := ""
		for i := 0; i < depth; i++ {
			prefix += "--"
		}
		fmt.Fprintf(w, "%s[%s:%s]\n", prefix, cur.Name(), cur.Get())

		for _, childName := range cur.Keys() {
			childPtr := cur.Key(childName)
			if childPtr == nil {
				continue
			}
			child := *childPtr
			if child == nil {
				continue
			}
			walkFunc(child, depth+1)
		}
	}

	walkFunc(k, 0)
}
