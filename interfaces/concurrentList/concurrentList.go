// This package contains the interface that represents a skiplist.
package concurrentList

import (
	"cmp"
	"context"
)

// Abstract function that represents a check function
type UpdateCheck[K cmp.Ordered, V any] func(key K, currValue V, exists bool) (newValue V, err error)

// Concrete implementation of a pair
type Pair[K cmp.Ordered, V any] struct {
	Key   K
	Value V
}

// Contains the basic abilities of any skiplist
type SkipList[K cmp.Ordered, V any] interface {
	Upsert(key K, check UpdateCheck[K, V]) (updated bool, err error)
	Remove(key K) (removedValue V, removed bool)
	Find(key K) (foundValue V, found bool)
	Query(ctx context.Context, start K, end K) (results []Pair[K, V], err error)
}
