package httpHandlers

import (
	"encoding/json"

	"github.com/RICE-COMP318-FALL23/owldb-p1group11/interfaces/systemAccessor"
)

// A type that satisfies the type bound needed to send a patch document command
type PatchCommand struct {
	systemAccessor.GetPather
	patches
	user string
}

// Basic getter
func (p PatchCommand) GetUser() string {
	return p.user
}

// Simple type for an array of patches (helpful when unmarshaling)
type patches []systemAccessor.PatchCommand

// Basic Getter
func (p patches) GetPatchCommands() []systemAccessor.PatchCommand {
	return p
}

// Simple type for an a single patch operation (helpful when unmarshaling)
type patch struct {
	Op          systemAccessor.PATCHoperations `json:"op"`
	JsonPointer string                         `json:"path"`
	Value       json.RawMessage                `json:"value"`
}

// Basic Getter
func (p patch) GetOp() systemAccessor.PATCHoperations {
	return p.Op
}

// Basic Getter
func (p patch) GetJsonPointer() string {
	return p.JsonPointer
}

// Basic Getter
func (p patch) GetValue() json.RawMessage {
	return p.Value
}
