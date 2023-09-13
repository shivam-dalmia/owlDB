package database

import (
	"bytes"
	"testing"
)

func TestGetDatabaseInvalid(t *testing.T) {
	system := System{}
	system.createDatabase("bozo database")

	_, err := system.getDatabase("database")
	if err == nil {
		t.Error(err)
	}
}

func TestGetDatabaseValid(t *testing.T) {
	system := System{}
	system.createDatabase("bozo database")

	_, err := system.getDatabase("bozo database")
	if err != nil {
		t.Error(err)
	}
}

func TestDocumentValid(t *testing.T) {
	system := System{}
	system.createDatabase("bozo database")

	database, _ := system.getDatabase("bozo database")
	contents := []byte{}
	database.addDocument(" ", "new doc", contents, "jusancruz")

	_, err := database.getDocument("new doc")
	if err != nil {
		t.Error(err)
	}
}

func TestDocumentInvalid(t *testing.T) {
	system := System{}
	system.createDatabase("bozo database")

	database, _ := system.getDatabase("bozo database")
	contents := []byte{}
	database.addDocument(" ", "new doc", contents, "jusancruz")

	_, err := database.getDocument("new")
	if err == nil {
		t.Error(err)
	}
}

func TestContents(t *testing.T) {
	system := System{}
	system.createDatabase("bozo database")

	database, _ := system.getDatabase("bozo database")
	database.addDocument(" ", "new doc", []byte{}, "jusancruz")
	doc, _ := database.getDocument("new doc")

	contents := []byte{1, 0, 1}
	doc.setContents(contents, "jusancruz")
	cont := doc.GetContents()

	if !(bytes.Equal(contents, cont)) {
		t.Error()
	}
}

func TestCollectionValid(t *testing.T) {
	system := System{}
	system.createDatabase("bozo database")

	database, _ := system.getDatabase("bozo database")
	database.addDocument(" ", "new doc", []byte{}, "jusancruz")
	doc, _ := database.getDocument("new doc")

	doc.createCollection("collection1")
	_, err := doc.getCollection("collection1")
	if err != nil {
		t.Error(err)
	}
}
