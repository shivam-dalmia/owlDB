package owlDB

import (
	"encoding/json"
	"testing"

	"github.com/RICE-COMP318-FALL23/owldb-p1group11/interfaces/IDocument"
	"github.com/RICE-COMP318-FALL23/owldb-p1group11/jsonSchema"
	"github.com/RICE-COMP318-FALL23/owldb-p1group11/owlDB/document"
	"github.com/RICE-COMP318-FALL23/owldb-p1group11/skiplist"
)

var schemaFileName = "./schemas/schemaEmpty.json"
var schema, _ = jsonSchema.NewSchema(schemaFileName)

type DocumentFactoryFunc func(string, []byte, string) IDocument.IDocument

func (d DocumentFactoryFunc) NewDocument(path string, contents []byte, user string) IDocument.IDocument {
	return d(path, contents, user)
}

func MakeDocument(path string, contents []byte, user string) IDocument.IDocument {
	var doc document.Document
	doc.SetContents(contents, user)
	doc.SetRelativePath(path, user)
	return &doc
}

// check behavior when database does not exist
func TestGetDatabaseInvalid(t *testing.T) {
	skipList := skiplist.New[string, Database]()
	system := NewSystem(skipList, schema, DocumentFactoryFunc(MakeDocument))
	system.CreateDatabase("bozo database")

	_, err := system.GetDatabase("database")
	if err == nil {
		t.Error(err)
	}
}

// check behavior when database does exist
func TestGetDatabaseValid(t *testing.T) {
	skipList := skiplist.New[string, Database]()
	system := NewSystem(skipList, schema, DocumentFactoryFunc(MakeDocument))
	system.CreateDatabase("bozo database")

	_, err := system.GetDatabase("bozo database")
	if err != nil {
		t.Error(err)
	}
}

// check behavior when document does exist
func TestGetDocumentValid(t *testing.T) {
	skipList := skiplist.New[string, Database]()
	system := NewSystem(skipList, schema, DocumentFactoryFunc(MakeDocument))
	system.CreateDatabase("bozo database")

	database, _ := system.GetDatabase("bozo database")
	jsonContents := "{ }"
	contents, err := json.Marshal(jsonContents)
	if err != nil {
		t.Error(err)
	}

	database.AddDocument("", "new doc", contents, "jusancruz")
	_, err = database.GetDocument("new doc")
	if err != nil {
		t.Error(err)
	}
}

// check behavior when document does not exist
func TestGetDocumentInvalid(t *testing.T) {
	skipList := skiplist.New[string, Database]()
	system := NewSystem(skipList, schema, DocumentFactoryFunc(MakeDocument))
	system.CreateDatabase("bozo database")

	database, _ := system.GetDatabase("bozo database")
	jsonContents := "{ }"
	contents, err := json.Marshal(jsonContents)
	if err != nil {
		t.Error(err)
	}
	database.AddDocument("", "new doc", contents, "jusancruz")

	_, err = database.GetDocument("new")
	if err == nil {
		t.Error(err)
	}
}

func TestNewSchema(t *testing.T) {
	_, err := jsonSchema.NewSchema("./schemas/schema1.json")
	if err != nil {
		t.Error(err)
	}
}

func TestBadPathSchema(t *testing.T) {
	_, err := jsonSchema.NewSchema("./schema/schema1.json")
	if err == nil {
		t.Error(err)
	}
}

func TestInvalidAddDocument(t *testing.T) {
	schema2, err := jsonSchema.NewSchema("./schemas/schema2.json")
	if err != nil {
		t.Error(err)
	}

	skipList := skiplist.New[string, Database]()
	system := NewSystem(skipList, schema2, DocumentFactoryFunc(MakeDocument))
	system.CreateDatabase("bozo database")

	database, _ := system.GetDatabase("bozo database")
	jsonContents := "{ }"
	contents, err := json.Marshal(jsonContents)
	if err != nil {
		t.Error(err)
	}

	_, err = database.AddDocument("", "new doc", contents, "jusancruz")
	if err == nil {
		t.Error(err)
	}

}
