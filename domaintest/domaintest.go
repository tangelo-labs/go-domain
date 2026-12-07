// Package domaintest provides helpers for testing code that uses the domain
// package.
package domaintest

import (
	"testing"

	"github.com/tangelo-labs/go-domain"
)

// SetIDGenerator replaces the domain ID generator for the duration of the
// given test, restoring the default ULID generator when the test finishes.
//
// Tests using it must not run in parallel, as the generator is global.
func SetIDGenerator(t testing.TB, fn func() domain.ID) {
	t.Helper()

	domain.SetIDGenerator(fn)
	t.Cleanup(func() { domain.SetIDGenerator(domain.ULIDGenerator) })
}
