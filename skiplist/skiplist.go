// This package contains the concrete implementation of a skiplist.
package skiplist

import (
	"cmp"
	"context"
	"math/rand"
	"slices"
	"sync"
	"sync/atomic"
	"time"

	"github.com/RICE-COMP318-FALL23/owldb-p1group11/interfaces/concurrentList"
)

// Concrete implementation of a node in the skiplist
type node[K cmp.Ordered, V any] struct {
	sync.Mutex
	key         K                            // key of ordered Generic type
	value       V                            // value of any Generic type
	topLevel    int                          // highest level the node will appear in skiplist
	marked      atomic.Bool                  // marked for removal
	fullyLinked atomic.Bool                  // node is fully linked in skiplist
	next        []atomic.Pointer[node[K, V]] // next node in skiplist at each level
}

// Concrete implementation of a concurrent-safe List
type SkipList[K cmp.Ordered, V any] struct {
	head      *node[K, V]  // pointer to head node
	tail      *node[K, V]  // pointer to tail node
	timeStamp atomic.Int64 // atomic counter of inserts and removes
}

// Initializes a new skiplist
func New[K cmp.Ordered, V any]() *SkipList[K, V] {
	// initialize head and tail nodes
	tail := new(node[K, V])
	head := new(node[K, V])
	head.topLevel = rand.Intn(7) + 3
	tail.topLevel = head.topLevel
	head.marked.Store(false)
	tail.marked.Store(false)
	head.next = make([]atomic.Pointer[node[K, V]], head.topLevel+1)
	tail.next = make([]atomic.Pointer[node[K, V]], tail.topLevel+1)

	level := 0
	for level <= head.topLevel {
		head.next[level].Store(tail)
		level += 1
	}

	head.fullyLinked.Store(true)
	tail.fullyLinked.Store(true)

	return &SkipList[K, V]{head: head, tail: tail}
}

// Finds a node in the skiplist with the given key
func (s *SkipList[K, V]) Find(key K) (V, bool) {
	levelFound, _, succs := s.find(key)
	if levelFound == -1 {
		return *new(V), false
	}
	found := succs[levelFound]
	return found.value, found.fullyLinked.Load() && !found.marked.Load()
}

// Inserts or updates a node in the skiplist with the given key
func (s *SkipList[K, V]) Upsert(key K, check concurrentList.UpdateCheck[K, V]) (bool, error) {
	//find node and if it already exists in skiplist and lock it
	foundNode, exists := s.findNode(key)
	foundNode.Lock()
	defer foundNode.Unlock()

	// use check function to update value
	newValue, err := check(foundNode.key, foundNode.value, exists)
	if err != nil {
		return false, err
	}

	// if already exists then change value, update atomic counter
	if exists {
		foundNode.value = newValue
		s.timeStamp.Store(time.Now().UnixMilli())
		return true, nil
	}

	// if does not exist, insert into skiplist
	if s.insert(key, newValue) {
		return false, nil
	}

	// otherwise do not update with no error
	return false, nil
}

// Removes a node from the skiplist with the given key
func (s *SkipList[K, V]) Remove(key K) (removedValue V, removed bool) {
	var victim *node[K, V] // Victim node to remove
	isMarked := false      // Have we already marked the victim?
	topLevel := -1         // Top level of victim node

	// Keep trying to remove until success/failure
	for {
		// Find victim (or fail), lock and mark it on first iteration
		levelFound, preds, succs := s.find(key)
		if levelFound != -1 {
			victim = succs[levelFound]
		}

		if !isMarked {
			// First time through
			if levelFound == -1 {
				// No matching node found
				return *new(V), false
			}
			if !victim.fullyLinked.Load() {
				// Victim not yet inserted
				return *new(V), false
			}
			if victim.marked.Load() {
				// Victim already being removed
				// Lock all predecessors
				// If all locked and still valid, remove node
				return *new(V), false
			}
			if victim.topLevel != levelFound {
				// Wasn't fullyLinked when found
				return *new(V), false
			}

			topLevel = victim.topLevel
			victim.Lock()
			if victim.marked.Load() {
				// Another remove call beat us
				victim.Unlock()
				return *new(V), false
			}
			victim.marked.Store(true)
			isMarked = true
		}

		// Victim is locked and marked
		highestLocked := -1
		level := 0
		valid := true
		var locked []*node[K, V]

		// While valid keep going up the skiplist
		for valid && (level <= topLevel) {
			pred := preds[level]
			if !slices.Contains[[]*node[K, V], *node[K, V]](locked, preds[level]) {
				preds[level].Lock()
				locked = append(locked, preds[level])
			}
			highestLocked = level
			successor := pred.next[level].Load() == victim
			valid = !pred.marked.Load() && successor
			level += 1
		}

		// if no longer valid, unlock preds and try again
		if !valid {
			// Unlock
			level = highestLocked
			for level >= 0 {
				idx := slices.Index(locked, preds[level])
				if idx != -1 {
					locked = append(locked[:idx], locked[idx+1:]...)
					preds[level].Unlock()
				}
				level -= 1
			}

			// Predecessors changed, try again
			// victim remains locked and marked
			continue
		}

		// All preds are locked and valid, unlink
		level = topLevel
		for level >= 0 {
			preds[level].next[level].Store(victim.next[level].Load())
			level -= 1
		}

		// Completed remove, update timeStamp
		s.timeStamp.Store(time.Now().UnixMilli())

		// Unlock
		victim.Unlock()
		level = highestLocked
		for level >= 0 {
			idx := slices.Index(locked, preds[level])
			if idx != -1 {
				locked = append(locked[:idx], locked[idx+1:]...)
				preds[level].Unlock()
			}
			level -= 1
		}

		return victim.value, true
	}
}

// Returns all the key-value pairs stored in the skiplist between two key values (inclusive)
func (s *SkipList[K, V]) Query(ctx context.Context, start K, end K) ([]concurrentList.Pair[K, V], error) {
	for {
		// get current time stamp
		oldTimeStamp := s.timeStamp.Load()

		// if start is zero-value, then start with head's successor on level 0
		if start == *new(K) {
			start = s.head.next[0].Load().key
		}

		// look for starting node
		levelFound, _, succs := s.find(start)
		var currNode *node[K, V]
		if levelFound == -1 {
			currNode = succs[0]
		} else {
			currNode = succs[levelFound]
		}

		// create output
		output := make([]concurrentList.Pair[K, V], 0)
		for (end == *new(K) || currNode.key <= end) && currNode.key != *new(K) {
			output = append(output, concurrentList.Pair[K, V]{Key: currNode.key, Value: currNode.value})
			currNode = currNode.next[0].Load()
		}

		// check if context is cancelled
		select {
		case <-ctx.Done():
			return nil, ctx.Err()
		default:
			// compare atomic time stamp to before output was created
			if oldTimeStamp == s.timeStamp.Load() {
				return output, nil
			}
		}

	}
}

// Finds the node in the skiplist with the given key
func (s *SkipList[K, V]) findNode(key K) (*node[K, V], bool) {
	foundLevel, _, succs := s.find(key)
	if foundLevel == -1 {
		return new(node[K, V]), false
	}
	found := succs[foundLevel]
	return found, found.fullyLinked.Load() && !found.marked.Load()
}

// Finds the predecessor and successor nodes of a given key and the first level the key is found (if applicable)
func (s *SkipList[K, V]) find(key K) (int, []*node[K, V], []*node[K, V]) {
	foundLevel := -1
	pred := s.head
	level := s.head.topLevel

	preds := make([]*node[K, V], s.head.topLevel+1)
	succs := make([]*node[K, V], s.head.topLevel+1)
	for level >= 0 {
		curr := pred.next[level].Load()
		// check if past the key or reached the end of the skiplist
		for key > curr.key && curr.key != *new(K) {
			pred = curr
			curr = pred.next[level].Load()
		}
		// sets the first level the key is found if it exists in skiplist
		if foundLevel == -1 && key == curr.key {
			foundLevel = level
		}
		preds[level] = pred
		succs[level] = curr
		level -= 1
	}

	return foundLevel, preds, succs
}

// Inserts a new node into the skiplist
func (s *SkipList[K, V]) insert(key K, value V) bool {
	// Pick random top level
	topLevel := s.randomLevelGenerator()

	// Keep trying to insert until success/failure
	for {
		levelFound, preds, succs := s.find(key)
		if levelFound != -1 {
			found := succs[levelFound]
			if !found.marked.Load() {
				// Node is being added, wait for other insert to finish
				for !found.fullyLinked.Load() {
				}
				// Did not insert this key/value pair
				return false
			}

			// Found node is being removed, try again
			continue
		}

		// If not, lock all predecessors
		highestLocked := -1
		valid := true
		level := 0
		var locked []*node[K, V]

		// Lock all predecessors
		for valid && level <= topLevel {
			if !slices.Contains[[]*node[K, V], *node[K, V]](locked, preds[level]) {
				preds[level].Lock()
				locked = append(locked, preds[level])
			}
			highestLocked = level

			// Check if pred/succ are still valid
			unmarked := !preds[level].marked.Load() && !succs[level].marked.Load()
			connected := preds[level].next[level].Load() == succs[level]
			valid = unmarked && connected
			level = level + 1
		}

		if !valid {
			// Predecessors or successors changed,
			// unlock and try again
			level = highestLocked
			for level >= 0 {
				idx := slices.Index(locked, preds[level])
				if idx != -1 {
					locked = append(locked[:idx], locked[idx+1:]...)
					preds[level].Unlock()
				}
				level -= 1
			}
			continue
		}

		node := s.newNode(key, value, topLevel)

		level = 0
		for level <= topLevel {
			node.next[level].Store(succs[level])
			level += 1
		}

		// Add to skip list from bottom up
		level = 0
		for level <= topLevel {
			preds[level].next[level].Store(node)
			level += 1
		}

		// Node has been added, update timeclock before unlocking
		s.timeStamp.Store(time.Now().UnixMilli())
		node.fullyLinked.Store(true)

		// Unlock
		level = highestLocked
		for level >= 0 {
			idx := slices.Index(locked, preds[level])
			if idx != -1 {
				locked = append(locked[:idx], locked[idx+1:]...)
				preds[level].Unlock()
			}
			level -= 1
		}

		return true
	}
}

// Creates a new node
func (s *SkipList[K, V]) newNode(key K, value V, topLevel int) *node[K, V] {
	newNode := node[K, V]{
		key:      key,
		value:    value,
		topLevel: topLevel,
		next:     make([]atomic.Pointer[node[K, V]], s.head.topLevel+1)}

	return &newNode
}

// Randomly generates a top level for a node in the skiplist
func (s *SkipList[K, V]) randomLevelGenerator() int {
	level := 0
	for {
		chance := rand.Float64()
		if chance < 0.5 {
			level += 1
			// top level of any node cannot exceed max level
			if level == s.head.topLevel {
				return level
			}
		} else {
			return level
		}
	}
}
