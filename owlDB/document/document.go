package document

import (
	"encoding/json"
	"sync"
	"time"

	"github.com/RICE-COMP318-FALL23/owldb-p1group11/interfaces/IDocument"
)

type Document struct {
	relativePath string
	metadata     IDocument.Metadata
	contents     json.RawMessage
	collections  sync.Map /*[string]*collection*/
}

func (d *Document) GetRelativePath() string {
	return d.relativePath
}
func (d *Document) GetContents() json.RawMessage {
	return d.contents
}
func (d *Document) GetMeta() IDocument.Metadata {
	return d.metadata
}

func (d *Document) SetContents(contents []byte, user string) {
	d.metadata.LastModifiedBy = user
	d.metadata.LastModifiedAt = time.Now().UnixMilli()
	d.contents = contents
}

func (d *Document) SetRelativePath(path string, user string) {
	d.metadata.LastModifiedBy = user
	d.metadata.LastModifiedAt = time.Now().UnixMilli()
	d.relativePath = path
}

/* func (d *Document) GetCollection(name string) (*owlDB.Collection, error) {
	value, ok := d.collections.Load(name)
	if !ok {
		return nil, errors.New("collection not found")
	}
	return value.(*owlDB.Collection), nil
}

func (d *Document) CreateCollection(name string) {
	d.collections.Store(name, &owlDB.Collection{})
} */
