package systemAccessor

import (
	"encoding/json"
	"fmt"
	"strconv"

	"github.com/RICE-COMP318-FALL23/owldb-p1group11/interfaces/ISystemAccessor"
	"github.com/RICE-COMP318-FALL23/owldb-p1group11/jsonvisit"
	"github.com/RICE-COMP318-FALL23/owldb-p1group11/pathparsing"
)

type jsonPatchVisitor struct {
	command     ISystemAccessor.PatchCommand
	currentPath []string
}

func NewJsonPatcher(command ISystemAccessor.PatchCommand) (jsonPatchVisitor, error) {
	p, err := pathparsing.ParsePath(command.GetJsonPointer())
	if err != nil || p[len(p)-1] == "" {
		return jsonPatchVisitor{}, fmt.Errorf("malformed json pointer")
	}
	return jsonPatchVisitor{command, p}, nil
}

func (v jsonPatchVisitor) Patch(udoc any) (any, error) {
	return jsonvisit.Accept[any](udoc, v)
}

// Process JSON Map by iterating through map and calling Accept
func (v jsonPatchVisitor) Map(m map[string]any) (any, error) {
	if len(v.currentPath) == 1 && v.command.GetOp() == ISystemAccessor.ObjectAdd {
		var val any
		err := json.Unmarshal(v.command.GetValue(), &val)
		if err != nil {
			return nil, fmt.Errorf("patch value is malformed")
		}
		m[v.currentPath[0]] = val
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
	m[nextKey] = val
	return m, nil
}

// Process JSON slice by iterating through slice and calling Accept
func (v jsonPatchVisitor) Slice(s []any) (any, error) {
	if len(v.currentPath) == 0 {
		switch v.command.GetOp() {
		case ISystemAccessor.ArrayAdd:
			var val any
			err := json.Unmarshal(v.command.GetValue(), &val)
			if err != nil {
				return nil, fmt.Errorf("patch value is malformed")
			}
			fmt.Printf("VAL IS %d", val)
			s = append(s, val)
			return s, nil
		case ISystemAccessor.ArrayRemove:
			var val any
			err := json.Unmarshal(v.command.GetValue(), &val)
			if err != nil {
				return nil, fmt.Errorf("patch value is malformed")
			}
			remove := -1
			for i := range s {
				if jsonvisit.Equal(s[i], val) {
					remove = i
					break
				}
			}
			if remove == -1 {
				return nil, fmt.Errorf("value is not in array")
			}
			s = append(s[:remove], s[remove+1:]...)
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
	s[nextIdx] = val
	return s, nil
}

// Process JSON bool by printing bool
func (v jsonPatchVisitor) Bool(b bool) (any, error) {
	return b, fmt.Errorf("bool is not a collection")
}

// Process JSON float
func (v jsonPatchVisitor) Float64(f float64) (any, error) {
	return f, fmt.Errorf("float is not a collection")
}

// Process JSON string
func (v jsonPatchVisitor) String(s string) (any, error) {
	return s, fmt.Errorf("string is not a collection")
}

// Process JSON null value
func (v jsonPatchVisitor) Null() (any, error) {
	return nil, fmt.Errorf("null is not a collection")
}
