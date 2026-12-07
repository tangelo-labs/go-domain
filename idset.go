package domain

// IDSet is an unordered collection of unique IDs with constant-time lookups.
// Use it instead of IDs when checking membership repeatedly.
type IDSet map[ID]struct{}

// NewIDSet creates a set holding the given IDs.
func NewIDSet(ids ...ID) IDSet {
	s := make(IDSet, len(ids))
	for i := range ids {
		s.Add(ids[i])
	}

	return s
}

// Add inserts the given ID into this set.
func (s IDSet) Add(id ID) {
	s[id] = struct{}{}
}

// Remove deletes the given ID from this set, if present.
func (s IDSet) Remove(id ID) {
	delete(s, id)
}

// Has whether this set holds the given ID.
func (s IDSet) Has(id ID) bool {
	_, ok := s[id]

	return ok
}

// Len returns the number of IDs in this set.
func (s IDSet) Len() int {
	return len(s)
}

// IDs returns the IDs in this set as a list, in no particular order.
func (s IDSet) IDs() IDs {
	out := make([]ID, 0, len(s))
	for id := range s {
		out = append(out, id)
	}

	return out
}
