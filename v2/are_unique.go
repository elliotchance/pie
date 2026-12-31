package pie

// AreUnique will return true if the slice contains elements that are all
// different (unique) from each other.
func AreUnique[T comparable](ss []T) bool {
	if len(ss) < 2 {
		return true
	}

	seen := make(map[T]struct{}, len(ss))
	for _, value := range ss {
		if _, ok := seen[value]; ok {
			return false
		}
		seen[value] = struct{}{}
	}
	return true
}
