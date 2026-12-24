package pie

// Intersect returns items that exist in all lists.
//
// It returns slice without any duplicates.
// If zero slice arguments are provided, then nil is returned.
func Intersect[T comparable](ss []T, slices ...[]T) (ss2 []T) {
	if len(ss) == 0 || len(slices) == 0 {
		return nil
	}

	// Track only the values in the first slice. A value advances once per
	// slice and cannot catch up after missing a slice.
	seen := make(map[T]int)
	for _, el := range ss {
		seen[el] = 1
	}
	for i, slice := range slices {
		found := false
		for _, el := range slice {
			if seen[el] == i+1 {
				seen[el] = i + 2
				found = true
			}
		}
		if !found {
			return nil
		}
	}

	for el, count := range seen {
		if count == len(slices)+1 {
			ss2 = append(ss2, el)
		}
	}

	return
}
