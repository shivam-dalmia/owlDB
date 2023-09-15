package IDocument

type Metadata struct {
	CreatedBy      string `json:"createdBy"`
	CreatedAt      int64  `json:"createdAt"`
	LastModifiedBy string `json:"lastModifiedBy"`
	LastModifiedAt int64  `json:"lastModifiedAt"`
}

type IDocument interface {
	GetRelativePath() string
	GetContents() []byte
	GetMeta() Metadata
	SetRelativePath(string, string)
	SetContents([]byte, string)
}
