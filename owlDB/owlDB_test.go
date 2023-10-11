package owlDB

import (
	"encoding/json"
	"testing"

	"github.com/RICE-COMP318-FALL23/owldb-p1group11/jsonSchema"
	subscribeabledocument "github.com/RICE-COMP318-FALL23/owldb-p1group11/owlDB/subscribeable_document"
	"github.com/RICE-COMP318-FALL23/owldb-p1group11/skiplist"
)

var schemaFileName = "./schemas/schemaEmpty.json"
var schema, _ = jsonSchema.NewSchema(schemaFileName)

// check behavior when database does not exist
func TestGetDatabaseInvalid(t *testing.T) {
	skipList := skiplist.New[string, *Database]()
	system := NewSystem(skipList, schema, subscribeabledocument.DocumentFactoryFunc(subscribeabledocument.MakeDocument))
	system.CreateDatabase("bozo database")

	_, err := system.GetDatabase("database")
	if err == nil {
		t.Error(err)
	}
}

// check behavior when database does exist
func TestGetDatabaseValid(t *testing.T) {
	skipList := skiplist.New[string, *Database]()
	system := NewSystem(skipList, schema, subscribeabledocument.DocumentFactoryFunc(subscribeabledocument.MakeDocument))
	system.CreateDatabase("bozo database")

	_, err := system.GetDatabase("bozo database")
	if err != nil {
		t.Error(err)
	}
}

// check behavior when document does exist
func TestGetDocumentValid(t *testing.T) {
	skipList := skiplist.New[string, *Database]()
	system := NewSystem(skipList, schema, subscribeabledocument.DocumentFactoryFunc(subscribeabledocument.MakeDocument))
	system.CreateDatabase("bozo database")

	database, _ := system.GetDatabase("bozo database")
	jsonContents := "{ }"
	contents, err := json.Marshal(jsonContents)
	if err != nil {
		t.Error(err)
	}

	database.UpdateDocument("", "new doc", contents, "jusancruz", 0)
	_, err = database.GetDocument("new doc")
	if err != nil {
		t.Error(err)
	}
}

// check behavior when document does not exist
func TestGetDocumentInvalid(t *testing.T) {
	skipList := skiplist.New[string, *Database]()
	system := NewSystem(skipList, schema, subscribeabledocument.DocumentFactoryFunc(subscribeabledocument.MakeDocument))
	system.CreateDatabase("bozo database")

	database, _ := system.GetDatabase("bozo database")
	jsonContents := "{ }"
	contents, err := json.Marshal(jsonContents)
	if err != nil {
		t.Error(err)
	}
	database.UpdateDocument("", "new doc", contents, "jusancruz", 0)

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

func TestInvalidUpdateDocument(t *testing.T) {
	schema2, err := jsonSchema.NewSchema("./schemas/schema2.json")
	if err != nil {
		t.Error(err)
	}

	skipList := skiplist.New[string, *Database]()
	system := NewSystem(skipList, schema2, subscribeabledocument.DocumentFactoryFunc(subscribeabledocument.MakeDocument))
	system.CreateDatabase("bozo database")

	database, _ := system.GetDatabase("bozo database")
	jsonContents := "{ }"
	contents, err := json.Marshal(jsonContents)
	if err != nil {
		t.Error(err)
	}

	_, err = database.UpdateDocument("", "new doc", contents, "jusancruz", 0)
	if err == nil {
		t.Error(err)
	}

}
