package pie

// FindLast will return the index of the last element that equals lookingFor or
// -1 if no element is found.
//
// If the list is empty then -1 is always returned.
//
// When using slices of pointers it will only compare by address, not value.
func FindLast[T comparable](ss []T, lookingFor T) int {
	for idx := len(ss) - 1; idx >= 0; idx-- {
		if ss[idx] == lookingFor {
			return idx
		}
	}

	return -1
}
