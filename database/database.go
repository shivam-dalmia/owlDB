package database

import (
	"errors"
	"sync"
)

type system struct {
	databases sync.Map /*[string]database*/
}

func (s *system) createDatabase(name string) {
	s.databases.Store(name, database{})
}

func (s *system) getDatabase(name string) (*system, error) {
	value, ok := s.databases.Load(name)
	svalue := &value
	if !ok {
		return &system{}, errors.New("Database not found")
	}
	return svalue.(*system), nil
}

type database struct {
	documents sync.Map /*[string]document*/
}

type document struct {
	metadata    metadata
	contents    []byte
	collections sync.Map /*[string]collection*/
}

type collection struct {
	documents sync.Map /*[string]document*/
}

type metadata struct {
	createdBy      string
	createdAt      string
	lastModifiedBy string
	lastModifiedAt string
}
