package owlDB

import (
	"testing"
)

// check behavior when database does not exist
func TestGetDatabaseInvalid(t *testing.T) {
	system := System{}
	system.CreateDatabase("bozo database")

	_, err := system.GetDatabase("database")
	if err == nil {
		t.Error(err)
	}
}

// check behavior when database does exist
func TestGetDatabaseValid(t *testing.T) {
	system := System{}
	system.CreateDatabase("bozo database")

	_, err := system.GetDatabase("bozo database")
	if err != nil {
		t.Error(err)
	}
}

// check behavior when document does exist
func TestDocumentValid(t *testing.T) {
	system := System{}
	system.CreateDatabase("bozo database")

	database, _ := system.GetDatabase("bozo database")
	contents := []byte{}
	database.AddDocument("", "new doc", contents, "jusancruz")

	_, err := database.GetDocument("new doc")
	if err != nil {
		t.Error(err)
	}
}

// check behavior when document does not exist
func TestDocumentInvalid(t *testing.T) {
	system := System{}
	system.CreateDatabase("bozo database")

	database, _ := system.GetDatabase("bozo database")
	contents := []byte{}
	database.AddDocument("", "new doc", contents, "jusancruz")

	_, err := database.GetDocument("new")
	if err == nil {
		t.Error(err)
	}
}
