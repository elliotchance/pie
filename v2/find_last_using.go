package pie

// FindLastUsing will return the index of the last element when the callback
// returns true or -1 if no element is found. The elements are checked from last
// to first.
//
// If the list is empty then -1 is always returned.
func FindLastUsing[T any](ss []T, fn func(value T) bool) int {
	for idx := len(ss) - 1; idx >= 0; idx-- {
		if fn(ss[idx]) {
			return idx
		}
	}

	return -1
}
