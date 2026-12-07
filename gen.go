package domain

import (
	"crypto/rand"
	"time"

	"github.com/google/uuid"
	"github.com/oklog/ulid/v2"
)

// ULIDGenerator is the default ID generator function that uses ULID algorithm.
var ULIDGenerator = func() ID {
	return ID(ulid.MustNew(ulid.Timestamp(time.Now()), rand.Reader).String())
}

// UUIDGenerator is an ID generator function that uses UUID algorithm.
var UUIDGenerator = func() ID {
	return ID(uuid.New().String())
}

var idGenerator = ULIDGenerator

// SetIDGenerator sets the ID generator function. Call this function before
// using any of the ID generating functions, preferably in an init() function.
//
// By default, the ULID algorithm is used.
func SetIDGenerator(fn func() ID) {
	idGenerator = fn
}
