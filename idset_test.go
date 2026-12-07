package domain_test

import (
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/tangelo-labs/go-domain"
)

func TestIDSet(t *testing.T) {
	t.Run("GIVEN a set created with duplicated IDs THEN each ID is held once", func(t *testing.T) {
		s := domain.NewIDSet("a", "b", "a")

		require.Equal(t, 2, s.Len())
		require.True(t, s.Has("a"))
		require.True(t, s.Has("b"))
		require.False(t, s.Has("c"))
		require.ElementsMatch(t, domain.IDs{"a", "b"}, s.IDs())
	})

	t.Run("GIVEN an empty set WHEN adding and removing IDs THEN membership is updated", func(t *testing.T) {
		s := domain.NewIDSet()
		require.Equal(t, 0, s.Len())
		require.Empty(t, s.IDs())

		s.Add("a")
		s.Add("a")
		require.Equal(t, 1, s.Len())
		require.True(t, s.Has("a"))

		s.Remove("a")
		s.Remove("missing")
		require.Equal(t, 0, s.Len())
		require.False(t, s.Has("a"))
	})
}
