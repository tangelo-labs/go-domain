package domaintest_test

import (
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/tangelo-labs/go-domain"
	"github.com/tangelo-labs/go-domain/domaintest"
)

func TestSetIDGenerator(t *testing.T) {
	t.Run("GIVEN a fixed generator set for a test WHEN generating ids THEN the fixed value is returned", func(t *testing.T) {
		domaintest.SetIDGenerator(t, func() domain.ID { return "fixed" })

		require.Equal(t, domain.ID("fixed"), domain.NewID())
	})

	t.Run("GIVEN the previous test finished THEN the default ULID generator is restored", func(t *testing.T) {
		id := domain.NewID()

		require.NotEqual(t, domain.ID("fixed"), id)
		require.Len(t, id.String(), 26)
	})
}
