package domain_test

import (
	"encoding/json"
	"fmt"
	"reflect"
	"runtime"
	"sync"
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/tangelo-labs/go-domain"
)

func TestIDNew(t *testing.T) {
	t.Run("GIVEN an ID generator WHEN generating multiple ids in parallel THEN no collisions are detected", func(t *testing.T) {
		numCPU := runtime.NumCPU()
		if numCPU < 2 {
			t.Skip("this tests requires more than one CPU")
		}

		runtime.GOMAXPROCS(numCPU)

		max := 10000

		var generated sync.Map

		var wg sync.WaitGroup
		{
			for i := 1; i <= max; i++ {
				wg.Add(1)

				go func() {
					defer wg.Done()

					id := domain.NewID().String()

					runtime.Gosched()
					generated.Store(id, struct{}{})
				}()
			}
		}

		wg.Wait()

		itemsCount := 0

		generated.Range(func(key, value interface{}) bool {
			itemsCount++

			return true
		})

		require.Equal(t, max, itemsCount)
	})

	t.Run("GIVEN an ID generator WHEN generating multiple ids consecutively THEN no collisions are detected", func(t *testing.T) {
		generated := make(map[string]struct{})
		max := 1000000

		for i := 0; i < max; i++ {
			generated[domain.NewID().String()] = struct{}{}
		}

		require.Equal(t, max, len(generated))
	})
}

func TestSetIDGenerator(t *testing.T) {
	t.Run("GIVEN a generator setter function", func(t *testing.T) {
		t.Cleanup(func() { domain.SetIDGenerator(domain.ULIDGenerator) })

		t.Run("WHEN defining an UUID algorithm THEN generated ids have uuid format", func(t *testing.T) {
			domain.SetIDGenerator(domain.UUIDGenerator)

			id := domain.NewID().String()

			require.NotEmpty(t, id)
			require.Equal(t, 36, len(id))
		})

		t.Run("WHEN defining an ULID algorithm THEN generated ids have ulid format", func(t *testing.T) {
			domain.SetIDGenerator(domain.ULIDGenerator)

			id := domain.NewID().String()

			require.NotEmpty(t, id)
			require.Equal(t, 26, len(id))
		})

		t.Run("WHEN defining a fixed generator THEN generated ids have the same value", func(t *testing.T) {
			domain.SetIDGenerator(func() domain.ID {
				return "fixed"
			})

			require.Equal(t, "fixed", domain.NewID().String())
			require.Equal(t, "fixed", domain.NewID().String())
			require.Equal(t, "fixed", domain.NewID().String())
		})
	})
}

func TestIDBasic(t *testing.T) {
	var (
		idA domain.ID = "  "
		idB domain.ID
	)

	require.NotEmpty(t, idA)
	require.False(t, idA.IsEmpty())

	require.Empty(t, idB)
	require.True(t, idB.IsEmpty())

	require.False(t, idA.Equals(idB))
	require.False(t, idB.Equals(idA))

	makeA := domain.ID(idA.String())
	makeB := domain.ID(idB.String())

	require.True(t, idA.Equals(makeA))
	require.True(t, idB.Equals(makeB))
}

func TestIDMarshalingBinary(t *testing.T) {
	t.Run("GIVEN two random ids binary encoded", func(t *testing.T) {
		idA := domain.NewID()
		idB := domain.NewID()

		a, err := idA.MarshalBinary()
		require.NoError(t, err)
		require.NotEmpty(t, a)

		b, err := idB.MarshalBinary()
		require.NoError(t, err)
		require.NotEmpty(t, b)

		t.Run("WHEN unmarshaling them back THEN they have the same original values", func(t *testing.T) {
			var (
				aR domain.ID
				bR domain.ID
			)

			require.NoError(t, aR.UnmarshalBinary(a))
			require.True(t, idA.Equals(aR))

			require.NoError(t, bR.UnmarshalBinary(b))
			require.True(t, idB.Equals(bR))
		})
	})
}

func TestIDMarshalingText(t *testing.T) {
	t.Run("GIVEN two random ids text encoded", func(t *testing.T) {
		idA := domain.NewID()
		idB := domain.NewID()

		a, err := idA.MarshalText()
		require.NoError(t, err)
		require.NotEmpty(t, a)

		b, err := idB.MarshalText()
		require.NoError(t, err)
		require.NotEmpty(t, b)

		t.Run("WHEN unmarshaling them back THEN they have the same original values", func(t *testing.T) {
			var (
				aR domain.ID
				bR domain.ID
			)

			require.NoError(t, aR.UnmarshalText(a))
			require.True(t, idA.Equals(aR))

			require.NoError(t, bR.UnmarshalText(b))
			require.True(t, idB.Equals(bR))
		})
	})
}

func TestIDMarshalingJSON(t *testing.T) {
	t.Run("GIVEN two random ids json encoded", func(t *testing.T) {
		idA := domain.NewID()
		idB := domain.NewID()

		a, err := idA.MarshalJSON()
		require.NoError(t, err)
		require.NotEmpty(t, a)

		b, err := idB.MarshalJSON()
		require.NoError(t, err)
		require.NotEmpty(t, b)

		t.Run("WHEN unmarshaling them back THEN they have the same original values", func(t *testing.T) {
			var (
				aR domain.ID
				bR domain.ID
			)

			require.NoError(t, aR.UnmarshalJSON(a))
			require.True(t, idA.Equals(aR))

			require.NoError(t, bR.UnmarshalJSON(b))
			require.True(t, idB.Equals(bR))
		})
	})
}

func TestIDMarshalingJSONEdgeCases(t *testing.T) {
	t.Run("GIVEN an ID with characters that require escaping WHEN json round-tripping THEN the original value is kept", func(t *testing.T) {
		id := domain.ID("a\x00ñ\"b\\c")

		data, err := json.Marshal(id)
		require.NoError(t, err)
		require.True(t, json.Valid(data))

		var back domain.ID

		require.NoError(t, json.Unmarshal(data, &back))
		require.Equal(t, id, back)
	})

	t.Run("GIVEN a JSON null WHEN unmarshaling into an ID THEN the ID is left unchanged", func(t *testing.T) {
		var payload struct {
			ID domain.ID `json:"id"`
		}

		require.NoError(t, json.Unmarshal([]byte(`{"id":null}`), &payload))
		require.True(t, payload.ID.IsEmpty())

		payload.ID = "keep"
		require.NoError(t, json.Unmarshal([]byte(`{"id":null}`), &payload))
		require.Equal(t, domain.ID("keep"), payload.ID)
	})

	t.Run("GIVEN a JSON number WHEN unmarshaling into an ID THEN it is taken verbatim", func(t *testing.T) {
		var id domain.ID

		require.NoError(t, json.Unmarshal([]byte(`123`), &id))
		require.Equal(t, domain.ID("123"), id)
	})
}

func TestIDsFromStrings(t *testing.T) {
	tests := []struct {
		name string
		in   []string
		want domain.IDs
	}{
		{name: "nil", in: nil, want: nil},
		{name: "empty", in: []string{}, want: domain.IDs{}},
		{name: "values", in: []string{"a", "b", "a"}, want: domain.IDs{"a", "b", "a"}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			require.Equal(t, tt.want, domain.IDsFromStrings(tt.in))
		})
	}
}

func TestIDs_Strings(t *testing.T) {
	tests := []struct {
		name string
		in   domain.IDs
		want []string
	}{
		{name: "nil", in: nil, want: nil},
		{name: "empty", in: domain.IDs{}, want: []string{}},
		{name: "values", in: domain.IDs{"a", "b", "a"}, want: []string{"a", "b", "a"}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			require.Equal(t, tt.want, tt.in.Strings())
		})
	}

	t.Run("round trip with IDsFromStrings", func(t *testing.T) {
		ss := []string{"x", "y"}
		require.Equal(t, ss, domain.IDsFromStrings(ss).Strings())
	})
}

func TestIDs_Contains(t *testing.T) {
	tests := []struct {
		ids      domain.IDs
		contains domain.ID
		want     bool
	}{
		{
			ids:      []domain.ID{"a", "b", "c"},
			contains: "a",
			want:     true,
		},
		{
			ids:      []domain.ID{"a", "b", "c"},
			contains: "d",
			want:     false,
		},

		{
			ids:      []domain.ID{"a", "b", "c"},
			contains: "",
			want:     false,
		},

		{
			ids:      []domain.ID{},
			contains: "a",
			want:     false,
		},

		{
			ids:      []domain.ID{},
			contains: "",
			want:     false,
		},
	}

	for _, tt := range tests {
		t.Run(fmt.Sprintf("%+v contains %s", tt.ids, tt.contains), func(t *testing.T) {
			if got := tt.ids.Contains(tt.contains); got != tt.want {
				t.Errorf("Contains() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestIDs_Subtract(t *testing.T) {
	tests := []struct {
		name  string
		left  domain.IDs
		right domain.IDs
		want  domain.IDs
	}{
		{
			name:  "subtracts two empty sets",
			left:  nil,
			right: nil,
			want:  nil,
		},
		{
			name:  "{a,a,b,b,c,c} sub {a,b,c} = {}",
			left:  []domain.ID{"a", "a", "b", "b", "c", "c"},
			right: []domain.ID{"a", "b", "c"},
			want:  []domain.ID{},
		},
		{
			name:  "{a,b,c,d,d} sub {b,d} = {a,c}",
			left:  []domain.ID{"a", "b", "c", "d", "d"},
			right: []domain.ID{"b", "d"},
			want:  []domain.ID{"a", "c"},
		},
		{
			name:  "{a,b,c,d,d} sub {} = {a,b,c,d,d}",
			left:  []domain.ID{"a", "b", "c", "d", "d"},
			right: []domain.ID{},
			want:  []domain.ID{"a", "b", "c", "d", "d"},
		},
		{
			name:  "{a,b,c,d} sub {e} = {a,b,c,d}",
			left:  []domain.ID{"a", "b", "c", "d"},
			right: []domain.ID{"e"},
			want:  []domain.ID{"a", "b", "c", "d"},
		},
		{
			name:  "{} sub {a} = {}",
			left:  []domain.ID{},
			right: []domain.ID{"a"},
			want:  []domain.ID{},
		},
		{
			name:  "nil sub {a} = nil",
			left:  nil,
			right: []domain.ID{"a"},
			want:  nil,
		},
		{
			name:  "{a,b} sub nil = {a,b}",
			left:  []domain.ID{"a", "b"},
			right: nil,
			want:  []domain.ID{"a", "b"},
		},
		{
			name:  "{e} sub {a,b,c,d} = {e}",
			left:  []domain.ID{"e"},
			right: []domain.ID{"a", "b", "c", "d"},
			want:  []domain.ID{"e"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.left.Subtract(tt.right); !reflect.DeepEqual(got, tt.want) {
				t.Errorf("Subtract() = %v, want %v", got, tt.want)
			}
		})
	}

	t.Run("GIVEN an empty subtrahend WHEN modifying the result THEN the original list is untouched", func(t *testing.T) {
		left := domain.IDs{"a", "b"}

		got := left.Subtract(nil)
		got[0] = "z"

		require.Equal(t, domain.IDs{"a", "b"}, left)
	})
}

func TestIDs_ContainsAll(t *testing.T) {
	tests := []struct {
		name   string
		ids    domain.IDs
		others domain.IDs
		want   bool
	}{
		{name: "all present", ids: domain.IDs{"a", "b", "c"}, others: domain.IDs{"c", "a"}, want: true},
		{name: "one missing", ids: domain.IDs{"a", "b"}, others: domain.IDs{"a", "d"}, want: false},
		{name: "empty others", ids: domain.IDs{"a"}, others: nil, want: true},
		{name: "both empty", ids: nil, others: nil, want: true},
		{name: "empty ids", ids: nil, others: domain.IDs{"a"}, want: false},
		{name: "duplicated others", ids: domain.IDs{"a"}, others: domain.IDs{"a", "a"}, want: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			require.Equal(t, tt.want, tt.ids.ContainsAll(tt.others))
		})
	}
}

func TestIDs_ContainsAny(t *testing.T) {
	tests := []struct {
		name   string
		ids    domain.IDs
		others domain.IDs
		want   bool
	}{
		{name: "one present", ids: domain.IDs{"a", "b"}, others: domain.IDs{"z", "b"}, want: true},
		{name: "none present", ids: domain.IDs{"a", "b"}, others: domain.IDs{"y", "z"}, want: false},
		{name: "empty others", ids: domain.IDs{"a"}, others: nil, want: false},
		{name: "empty ids", ids: nil, others: domain.IDs{"a"}, want: false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			require.Equal(t, tt.want, tt.ids.ContainsAny(tt.others))
		})
	}
}

func TestIDs_Unique(t *testing.T) {
	tests := []struct {
		name string
		in   domain.IDs
		want domain.IDs
	}{
		{name: "nil", in: nil, want: nil},
		{name: "empty", in: domain.IDs{}, want: domain.IDs{}},
		{name: "no duplicates", in: domain.IDs{"a", "b"}, want: domain.IDs{"a", "b"}},
		{name: "keeps first occurrence order", in: domain.IDs{"b", "a", "b", "c", "a"}, want: domain.IDs{"b", "a", "c"}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			require.Equal(t, tt.want, tt.in.Unique())
		})
	}

	t.Run("does not share memory with the original list", func(t *testing.T) {
		in := domain.IDs{"a", "b"}

		got := in.Unique()
		got[0] = "z"

		require.Equal(t, domain.IDs{"a", "b"}, in)
	})
}

func TestIDs_Intersect(t *testing.T) {
	tests := []struct {
		name  string
		left  domain.IDs
		right domain.IDs
		want  domain.IDs
	}{
		{name: "{a,b,c} ∩ {c,a} = {a,c}", left: domain.IDs{"a", "b", "c"}, right: domain.IDs{"c", "a"}, want: domain.IDs{"a", "c"}},
		{name: "{a,a,b} ∩ {a} = {a}", left: domain.IDs{"a", "a", "b"}, right: domain.IDs{"a"}, want: domain.IDs{"a"}},
		{name: "{a,b} ∩ {} = {}", left: domain.IDs{"a", "b"}, right: nil, want: domain.IDs{}},
		{name: "{} ∩ {a} = {}", left: nil, right: domain.IDs{"a"}, want: domain.IDs{}},
		{name: "disjoint", left: domain.IDs{"a"}, right: domain.IDs{"b"}, want: domain.IDs{}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			require.Equal(t, tt.want, tt.left.Intersect(tt.right))
		})
	}
}

func TestIDs_Union(t *testing.T) {
	tests := []struct {
		name  string
		left  domain.IDs
		right domain.IDs
		want  domain.IDs
	}{
		{name: "{a,b} ∪ {b,c} = {a,b,c}", left: domain.IDs{"a", "b"}, right: domain.IDs{"b", "c"}, want: domain.IDs{"a", "b", "c"}},
		{name: "{a,a} ∪ {} = {a}", left: domain.IDs{"a", "a"}, right: nil, want: domain.IDs{"a"}},
		{name: "{} ∪ {b,a} = {b,a}", left: nil, right: domain.IDs{"b", "a"}, want: domain.IDs{"b", "a"}},
		{name: "{} ∪ {} = {}", left: nil, right: nil, want: domain.IDs{}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			require.Equal(t, tt.want, tt.left.Union(tt.right))
		})
	}
}
