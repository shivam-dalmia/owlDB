package databaseSystemAccessor

import (
	"encoding/json"
	"fmt"
	"strconv"

	"github.com/RICE-COMP318-FALL23/owldb-p1group11/interfaces/systemAccessor"
	"github.com/RICE-COMP318-FALL23/owldb-p1group11/jsonvisit"
	"github.com/RICE-COMP318-FALL23/owldb-p1group11/pathparsing"
)

// Use the visitor pattern to destructure untyped JSON data
type jsonPatchVisitor struct {
	command     systemAccessor.PatchCommand
	currentPath []string
}

// Make a new patcher that will execute a given command
func NewJsonPatcher(command systemAccessor.PatchCommand) (jsonPatchVisitor, error) {
	p, err := pathparsing.ParsePath(command.GetJsonPointer())
	if err != nil || p[len(p)-1] == "" {
		return jsonPatchVisitor{}, fmt.Errorf("malformed json pointer")
	}
	return jsonPatchVisitor{command, p}, nil
}

// Abstraction function so that the user doesn't have to know we are using a visitor
//
// Applies this visitor to a given set of data
func (v jsonPatchVisitor) Patch(udoc any) (any, error) {
	return jsonvisit.Accept[any](udoc, v)
}

// Process JSON Map
//   - If this map is the target of the path, add the k:v pair
//   - otherwise call accept on the next thing in the path
func (v jsonPatchVisitor) Map(m map[string]any) (any, error) {
	if len(v.currentPath) == 1 && v.command.GetOp() == systemAccessor.ObjectAdd {
		var val any
		err := json.Unmarshal(v.command.GetValue(), &val)
		if err != nil {
			return nil, fmt.Errorf("patch value is malformed")
		}
		if _, keyPresent := m[v.currentPath[0]]; !keyPresent {
			m[v.currentPath[0]] = val
		}
		return m, nil
	}

	nextKey := v.currentPath[0]
	if _, ok := m[nextKey]; !ok {
		return nil, fmt.Errorf("key %s not in map", v.currentPath[0])
	}
	v.currentPath = v.currentPath[1:]

	val, err := jsonvisit.Accept[any](m[nextKey], v)
	if err != nil {
		return nil, err
	}
	// update key with new value
	m[nextKey] = val
	return m, nil
}

// Process JSON slice
//   - If this slice is the target of the path, add or delete the value
//   - otherwise call accept on the next idx in the path
func (v jsonPatchVisitor) Slice(s []any) (any, error) {
	if len(v.currentPath) == 0 {
		var val any
		err := json.Unmarshal(v.command.GetValue(), &val)
		if err != nil {
			return nil, fmt.Errorf("patch value is malformed")
		}
		search := -1
		for i := range s {
			if jsonvisit.Equal(s[i], val) {
				search = i
				break
			}
		}
		switch v.command.GetOp() {

		case systemAccessor.ArrayAdd:
			if search == -1 {
				s = append(s, val)
			}
			return s, nil
		case systemAccessor.ArrayRemove:
			if search == -1 {
				return nil, fmt.Errorf("value is not in array")
			}
			s = append(s[:search], s[search+1:]...)
			return s, nil
		default:
			return nil, fmt.Errorf("can not add object to array")
		}
	}

	nextIdxStr := v.currentPath[0]
	nextIdx, err := strconv.Atoi(nextIdxStr)
	if err != nil {
		return false, fmt.Errorf("idx is not a number")
	}
	if nextIdx >= len(s) {
		return false, fmt.Errorf("idx is out of range")
	}

	v.currentPath = v.currentPath[1:]

	val, err := jsonvisit.Accept[any](s[nextIdx], v)
	if err != nil {
		return nil, err
	}
	// update idx with new value
	s[nextIdx] = val
	return s, nil
}

// Process JSON bool by printing bool
func (v jsonPatchVisitor) Bool(b bool) (any, error) {
	return b, fmt.Errorf("bool is not a map or slice")
}

// Process JSON float
func (v jsonPatchVisitor) Float64(f float64) (any, error) {
	return f, fmt.Errorf("float is not a map or slice")
}

// Process JSON string
func (v jsonPatchVisitor) String(s string) (any, error) {
	return s, fmt.Errorf("string is not a map or slice")
}

// Process JSON null value
func (v jsonPatchVisitor) Null() (any, error) {
	return nil, fmt.Errorf("null is not a map or slice")
}
