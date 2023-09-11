package database

type system struct {
	databases map[string]database
}

type database struct {
	documents map[string]document
}

type document struct {
	metadata    metadata
	contents    []byte
	collections map[string]collection
}

type collection struct {
	documents map[string]document
}

type metadata struct {
	createdBy      string
	createdAt      string
	lastModifiedBy string
	lastModifiedAt string
}
