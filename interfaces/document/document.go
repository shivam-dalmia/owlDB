package document

import "encoding/json"

type Metadata struct {
	CreatedBy      string `json:"createdBy"`
	CreatedAt      int64  `json:"createdAt"`
	LastModifiedBy string `json:"lastModifiedBy"`
	LastModifiedAt int64  `json:"lastModifiedAt"`
}

type Idocument interface {
	GetRelativePath() string
	GetContents() json.RawMessage
	GetMeta() Metadata
}
