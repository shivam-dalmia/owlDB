// This file contains an interface representing a document as well as a concrete Metadata implementation.
package IDocument

import "encoding/json"

// Concrete implementation of a document's metadata
type Metadata struct {
	CreatedBy      string `json:"createdBy"`
	CreatedAt      int64  `json:"createdAt"`
	LastModifiedBy string `json:"lastModifiedBy"`
	LastModifiedAt int64  `json:"lastModifiedAt"`
}

// Interface that captures the abilities to modify/access document components
type IDocument interface {
	GetRelativePath() string
	GetContents() json.RawMessage
	GetMeta() Metadata
	SetRelativePath(string, string)
	SetContents([]byte, string)
	Delete()
	SendUpdateStatus()
	SetInitialMeta(string)
}
