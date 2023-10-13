package databaseSystemAccessor

import (
	"encoding/base32"
	"fmt"
	"hash/fnv"
	"math/rand"
)

// Hash a string to a number
func hashStr(s string) int64 {
	h := fnv.New64a()
	h.Write([]byte(s))
	return int64(h.Sum64())
}

// Seed this with a deterministic string of your choice
func HashStringToName(seed string) string {
	r := rand.New(rand.NewSource(hashStr(seed)))
	b := make([]byte, 7)
	r.Read(b)
	b2 := make([]byte, 5)
	r.Read(b2)
	encoder := base32.StdEncoding.WithPadding(base32.NoPadding)
	return fmt.Sprintf("%s_%s", encoder.EncodeToString(b), encoder.EncodeToString(b2))
}
