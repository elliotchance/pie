package pie

// FindFirst will return the index of the first element that equals lookingFor
// or -1 if no element is found.
//
// If the list is empty then -1 is always returned.
//
// When using slices of pointers it will only compare by address, not value.
func FindFirst[T comparable](ss []T, lookingFor T) int {
	for idx, value := range ss {
		if value == lookingFor {
			return idx
		}
	}

	return -1
}
