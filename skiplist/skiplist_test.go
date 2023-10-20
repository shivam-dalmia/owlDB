package skiplist

import (
	"context"
	"errors"
	"fmt"
	"math/rand"
	"sync"
	"testing"
)

// Tests correct initialization of empty Skiplist
func TestNewSkiplist(t *testing.T) {
	skiplist := New[string, int]()
	if skiplist.head == nil {
		t.Error("head should be non-nil")
	}
	if skiplist.tail == nil {
		t.Error("tail should be non-nil")
	}
	if skiplist.timeStamp.Load() != 0 {
		t.Error("timeStamp should be 0")
	}
}

// Tests that find returns without error for an existing key
func TestFindExistingKey(t *testing.T) {
	skiplist := New[string, int]()
	check := func(name string, currValue int, exists bool) (int, error) {
		if exists {
			return currValue, nil
		} else {
			return 1, nil
		}
	}
	updated, err := skiplist.Upsert("1", check)
	if err != nil {
		t.Error(err)
	}
	if updated {
		t.Error("should not be updated")
	}

	value, found := skiplist.Find("1")
	if !found {
		t.Error("node does not exist")
	}
	if value != 1 {
		t.Error("value not set correctly")
	}
}

// Tests that errors are returned for trying to find a non-existant key
func TestFindNonExistingKey(t *testing.T) {
	skiplist := New[string, int]()

	value, found := skiplist.Find("1")
	if found {
		t.Error("node should not exist")
	}
	if value != 0 {
		t.Error("return non-zero value")
	}
}

// Tests that multiple sequential Upserts all succeed
func TestMultipleUpserts(t *testing.T) {
	skiplist := New[string, int]()
	check1 := func(name string, currValue int, exists bool) (int, error) {
		if exists {
			return currValue, nil
		} else {
			return 1, nil
		}
	}
	updated, err := skiplist.Upsert("1", check1)
	if err != nil {
		t.Error(err)
	}
	if updated {
		t.Error()
	}

	check2 := func(name string, currValue int, exists bool) (int, error) {
		if exists {
			return currValue, nil
		} else {
			return 2, nil
		}
	}
	updated, err = skiplist.Upsert("2", check2)
	if err != nil {
		t.Error(err)
	}
	if updated {
		t.Error()
	}

	check3 := func(name string, currValue int, exists bool) (int, error) {
		if exists {
			return 3, nil
		} else {
			return currValue, nil
		}
	}
	updated, err = skiplist.Upsert("1", check3)
	if err != nil {
		t.Error(err)
	}
	if !updated {
		t.Error()
	}

}

// Tests that Upsert works for a large amount of calls
func TestManyUpserts(t *testing.T) {
	skiplist := New[int, int]()
	check1 := func(key int, currValue int, exists bool) (int, error) {
		if exists {
			return currValue, nil
		} else {
			return currValue, nil
		}
	}
	for i := 1; i < 1000; i++ {
		updated, err := skiplist.Upsert(i, check1)
		if err != nil {
			t.Error(err)
		}
		if updated {
			t.Error()
		}
		_, exists := skiplist.Find(i)
		if !exists {
			t.Error("key not found")
		}
	}
}

// Tests that if replacement is not allowed then Upsert errors
func TestUpsertReplaceNotAllowed(t *testing.T) {
	skiplist := New[string, int]()
	check := func(name string, currValue int, exists bool) (int, error) {
		if exists {
			return currValue, errors.New("cannot update node, already exists")
		} else {
			return 1, nil
		}
	}
	updated, err := skiplist.Upsert("1", check)
	if err != nil {
		t.Error(err)
	}
	if updated {
		t.Error()
	}

	updated, err = skiplist.Upsert("1", check)
	if updated {
		t.Error()
	}
	if err == nil {
		t.Error()
	}
}

// Test Upsert is self-concurrent safe
func TestConcurrentUpserts(t *testing.T) {
	skiplist := New[string, int]()
	check1 := func(key string, currValue int, exists bool) (int, error) {
		if exists {
			return currValue, nil
		} else {
			return currValue, nil
		}
	}
	for i := 1; i < 100; i++ {
		name := fmt.Sprint(i)
		go func() {
			_, err := skiplist.Upsert(name, check1)
			if err != nil {
				t.Error(err)
			}
		}()
	}
}

// Tests that remove returns the removed value from the Skiplist
func TestRemove(t *testing.T) {
	skiplist := New[string, int]()
	check := func(name string, currValue int, exists bool) (int, error) {
		if exists {
			return currValue, nil
		} else {
			return 1, nil
		}
	}
	updated, err := skiplist.Upsert("1", check)
	if err != nil {
		t.Error(err)
	}
	if updated {
		t.Error()
	}

	value, removed := skiplist.Remove("1")
	if !removed {
		t.Error()
	}
	if value != 1 {
		t.Error()
	}

	value, found := skiplist.Find("1")
	if found {
		t.Error()
	}
	if value != 0 {
		t.Error()
	}

}

// Tests that a remove call does not do anything when the node is already marked
func TestRemoveAlreadyMarked(t *testing.T) {
	skiplist := New[string, int]()
	check := func(name string, currValue int, exists bool) (int, error) {
		if exists {
			return currValue, nil
		} else {
			return 1, nil
		}
	}
	updated, err := skiplist.Upsert("1", check)
	if err != nil {
		t.Error(err)
	}
	if updated {
		t.Error()
	}

	skiplist.head.next[0].Load().marked.Store(true)

	value, removed := skiplist.Remove("1")
	if removed {
		t.Error()
	}
	if value != 0 {
		t.Error()
	}

}

// Test that remove does not do anything when key does not exist in Skiplist
func TestRemoveNonExistantNode(t *testing.T) {
	skiplist := New[string, int]()

	value, removed := skiplist.Remove("1")
	if removed {
		t.Error()
	}
	if value != 0 {
		t.Error()
	}
}

// Test Remove is self-concurrent safe
func TestConcurrentRemove(t *testing.T) {
	skiplist := New[string, int]()
	check1 := func(key string, currValue int, exists bool) (int, error) {
		if exists {
			return currValue, nil
		} else {
			return currValue, nil
		}
	}
	var wg sync.WaitGroup
	wg.Add(99)
	for i := 1; i < 100; i++ {
		name := fmt.Sprint(i)
		go func() {
			_, err := skiplist.Upsert(name, check1)
			if err != nil {
				t.Error(err)
			}
			wg.Done()
		}()
	}
	wg.Wait()
	for i := 1; i < 100; i++ {
		name := fmt.Sprint(i)
		go func() {
			_, removed := skiplist.Remove(name)
			if !removed {
				t.Error()
			}
		}()
	}
}

// Test Upsert and Remove are concurrent safe with each other
func TestConcurrentUpsertRemove(t *testing.T) {
	skiplist := New[string, int]()
	check1 := func(key string, currValue int, exists bool) (int, error) {
		if exists {
			return currValue, nil
		} else {
			return currValue, nil
		}
	}
	for i := 1; i < 100; i++ {
		name := fmt.Sprint(i)
		_, err := skiplist.Upsert(name, check1)
		if err != nil {
			t.Error(err)
		}
	}
	for i := 1; i < 100; i++ {
		name := fmt.Sprint(i)
		go func() {
			choice := rand.Intn(2)
			if choice > 0 {
				_, err := skiplist.Upsert(name, check1)
				if err != nil {
					t.Error(err)
				}
			} else {
				skiplist.Remove(name)
			}
		}()
	}
}

// Tests that Query works on the whole interval
func TestQueryAll(t *testing.T) {
	skiplist := New[string, int]()
	check1 := func(name string, currValue int, exists bool) (int, error) {
		if exists {
			return currValue, nil
		} else {
			return 1, nil
		}
	}
	updated, err := skiplist.Upsert("1", check1)
	if err != nil {
		t.Error(err)
	}
	if updated {
		t.Error()
	}

	check2 := func(name string, currValue int, exists bool) (int, error) {
		if exists {
			return currValue, nil
		} else {
			return 2, nil
		}
	}
	updated, err = skiplist.Upsert("2", check2)
	if err != nil {
		t.Error(err)
	}
	if updated {
		t.Error()
	}

	check3 := func(name string, currValue int, exists bool) (int, error) {
		if exists {
			return 3, nil
		} else {
			return currValue, nil
		}
	}
	updated, err = skiplist.Upsert("1", check3)
	if err != nil {
		t.Error(err)
	}
	if !updated {
		t.Error()
	}

	check9 := func(name string, currValue int, exists bool) (int, error) {
		if exists {
			return currValue, nil
		} else {
			return 9, nil
		}
	}
	updated, err = skiplist.Upsert("9", check9)
	if err != nil {
		t.Error()
	}
	if updated {
		t.Error()
	}

	nodes, err := skiplist.Query(context.Background(), "0", "9")
	if err != nil {
		t.Error(err)
	}

	if nodes[0].Key != "1" || nodes[0].Value != 3 {
		t.Error()
	}

	if nodes[1].Key != "2" || nodes[1].Value != 2 {
		t.Error()
	}

	if nodes[2].Key != "9" || nodes[2].Value != 9 {
		t.Error()
	}

	if len(nodes) != 3 {
		t.Error()
	}

}

// Tests that Query works on a bounded interval
func TestQueryBounded(t *testing.T) {
	skiplist := New[string, int]()
	check1 := func(name string, currValue int, exists bool) (int, error) {
		if exists {
			return currValue, nil
		} else {
			return 1, nil
		}
	}
	updated, err := skiplist.Upsert("1", check1)
	if err != nil {
		t.Error(err)
	}
	if updated {
		t.Error()
	}

	check2 := func(name string, currValue int, exists bool) (int, error) {
		if exists {
			return currValue, nil
		} else {
			return 2, nil
		}
	}
	updated, err = skiplist.Upsert("2", check2)
	if err != nil {
		t.Error(err)
	}
	if updated {
		t.Error()
	}

	check3 := func(name string, currValue int, exists bool) (int, error) {
		if exists {
			return 3, nil
		} else {
			return currValue, nil
		}
	}
	updated, err = skiplist.Upsert("1", check3)
	if err != nil {
		t.Error(err)
	}
	if !updated {
		t.Error()
	}

	check9 := func(name string, currValue int, exists bool) (int, error) {
		if exists {
			return currValue, nil
		} else {
			return 9, nil
		}
	}
	updated, err = skiplist.Upsert("9", check9)
	if err != nil {
		t.Error(err)
	}
	if updated {
		t.Error()
	}

	nodes, err := skiplist.Query(context.Background(), "0", "5")
	if err != nil {
		t.Error(err)
	}

	if nodes[0].Key != "1" || nodes[0].Value != 3 {
		t.Error()
	}

	if nodes[1].Key != "2" || nodes[1].Value != 2 {
		t.Error()
	}

	if len(nodes) != 2 {
		t.Error()
	}

}

// Tests that Query errors (does not return anything) if cancelled before completion
func TestQueryWithCancelledContext(t *testing.T) {
	skiplist := New[string, int]()
	ctx := context.Background()
	ctx, cancel := context.WithCancel(ctx)
	cancel()

	_, err := skiplist.Query(ctx, "", "")
	if err == nil {
		t.Error()
	}
}
