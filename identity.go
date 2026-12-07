package domain

import (
	"bytes"
	"encoding/json"
)

// ID defines a globally unique identifier for an Entity.
type ID string

// NewID creates a new ID using an ULID generator.
func NewID() ID {
	return idGenerator()
}

// Equals returns true if this ID is equal to another.
func (id ID) Equals(other ID) bool {
	return id == other
}

// IsEmpty whether this ID is an empty ID or not (zero-valued).
func (id ID) IsEmpty() bool {
	return id == ""
}

// MarshalBinary encodes this ID as binary.
func (id ID) MarshalBinary() (data []byte, err error) {
	return []byte(id), nil
}

// UnmarshalBinary decodes this ID back from binary.
func (id *ID) UnmarshalBinary(data []byte) error {
	*id = ID(data)

	return nil
}

// MarshalJSON encodes this ID as JSON.
func (id ID) MarshalJSON() ([]byte, error) {
	return json.Marshal(string(id))
}

// UnmarshalJSON decodes this ID back from JSON. A JSON null leaves the ID
// unchanged, and any other non-string value (e.g. a number) is taken
// verbatim as the ID.
func (id *ID) UnmarshalJSON(data []byte) error {
	if bytes.Equal(data, []byte("null")) {
		return nil
	}

	if len(data) == 0 || data[0] != '"' {
		*id = ID(data)

		return nil
	}

	var s string
	if err := json.Unmarshal(data, &s); err != nil {
		return err
	}

	*id = ID(s)

	return nil
}

// MarshalText marshals into a textual form.
func (id ID) MarshalText() (text []byte, err error) {
	return []byte(id), nil
}

// UnmarshalText unmarshal a textual representation of an ID.
func (id *ID) UnmarshalText(text []byte) error {
	*id = ID(text)

	return nil
}

// String returns a string representation of this ID.
func (id ID) String() string {
	return string(id)
}

// IDsFromStrings converts a slice of strings into a list of IDs. A nil slice
// results in a nil list.
func IDsFromStrings(ss []string) IDs {
	if ss == nil {
		return nil
	}

	out := make([]ID, len(ss))
	for i := range ss {
		out[i] = ID(ss[i])
	}

	return out
}

// IDs a convenience definition for dealing with a collection of IDs in memory.
type IDs []ID

// Contains whether this list contains the specified ID.
func (ids IDs) Contains(id ID) bool {
	for _, i := range ids {
		if i.Equals(id) {
			return true
		}
	}

	return false
}

// ContainsAll whether this list contains every one of the specified IDs. An
// empty list of IDs is always contained.
func (ids IDs) ContainsAll(others IDs) bool {
	set := NewIDSet(ids...)

	for i := range others {
		if !set.Has(others[i]) {
			return false
		}
	}

	return true
}

// ContainsAny whether this list contains at least one of the specified IDs.
func (ids IDs) ContainsAny(others IDs) bool {
	set := NewIDSet(ids...)

	for i := range others {
		if set.Has(others[i]) {
			return true
		}
	}

	return false
}

// Unique returns a new list with duplicated IDs removed, keeping the order of
// their first occurrence. A nil list results in a nil list.
func (ids IDs) Unique() IDs {
	if ids == nil {
		return nil
	}

	seen := make(IDSet, len(ids))
	out := make([]ID, 0, len(ids))

	for i := range ids {
		if seen.Has(ids[i]) {
			continue
		}

		seen.Add(ids[i])
		out = append(out, ids[i])
	}

	return out
}

// Intersect returns a new list with the unique IDs present in both lists,
// keeping the order of the current list. Examples:
//
// * {a,b,c} Intersect {c,a} = {a,c}.
// * {a,a,b} Intersect {a} = {a}.
// * {a,b} Intersect {} = {}.
func (ids IDs) Intersect(others IDs) IDs {
	in := NewIDSet(others...)
	seen := make(IDSet, len(ids))
	out := make([]ID, 0)

	for i := range ids {
		if !in.Has(ids[i]) || seen.Has(ids[i]) {
			continue
		}

		seen.Add(ids[i])
		out = append(out, ids[i])
	}

	return out
}

// Union returns a new list with the unique IDs present in either list, keeping
// the order of their first occurrence, current list first. Examples:
//
// * {a,b} Union {b,c} = {a,b,c}.
// * {a,a} Union {} = {a}.
func (ids IDs) Union(others IDs) IDs {
	all := make([]ID, 0, len(ids)+len(others))
	all = append(all, ids...)
	all = append(all, others...)

	return IDs(all).Unique()
}

// Subtract returns a new list in which the provided list is subtracted from the
// current list. The result never shares memory with the current list, and a
// nil list results in a nil list. Examples:
//
// * {} Subtract {} = {}.
// * {a,b,c,d,d} Subtract {b,d} = {a,c}.
// * {a,b,c,d} Subtract {} = {a,b,c,d}.
// * {a,b,c,d} Subtract {e} = {a,b,c,d}.
func (ids IDs) Subtract(others IDs) IDs {
	if ids == nil {
		return nil
	}

	out := NewIDSet(others...)
	diff := make([]ID, 0, len(ids))

	for i := range ids {
		if out.Has(ids[i]) {
			continue
		}

		diff = append(diff, ids[i])
	}

	return diff
}

// Strings converts this list of IDs into a slice of strings. A nil list
// results in a nil slice.
func (ids IDs) Strings() []string {
	if ids == nil {
		return nil
	}

	out := make([]string, len(ids))
	for i := range ids {
		out[i] = string(ids[i])
	}

	return out
}
