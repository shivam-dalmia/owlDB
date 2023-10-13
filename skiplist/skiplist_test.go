package skiplist

import (
	"context"
	"errors"
	"testing"
)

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
