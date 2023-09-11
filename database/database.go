package database

type system struct {
	databases map[string]database
}

type database struct {
	documents map[string]document
}

type document struct {
	metadata    map[string]string
	contents    []byte
	collections map[string]collection
}

type collection struct {
	documents map[string]document
}
