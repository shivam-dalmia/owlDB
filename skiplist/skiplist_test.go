package skiplist

import "testing"

func TestNewSkiplist(t *testing.T) {
	Skiplist := New[string, int]()
	if Skiplist.head == nil {
		t.Error()
	}
	if Skiplist.tail == nil {
		t.Error()
	}
}
