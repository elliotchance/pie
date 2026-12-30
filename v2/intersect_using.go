package pie

// IntersectUsing returns the values in ss that occur in every other slice.
// It uses equal to check both membership and duplicates, keeping the first
// occurrence in ss. With no other slices or no matches it returns nil.
// The equal function should define an equivalence relation. Membership
// and duplicate checks scan slices linearly for each candidate. For large
// slices of comparable values, prefer Intersect when == is sufficient.
func IntersectUsing[T any](ss []T, equal func(a, b T) bool, slices ...[]T) []T {
	if len(slices) == 0 {
		return nil
	}

	var result []T
	for _, value := range ss {
		matches := func(other T) bool { return equal(value, other) }
		if Any(result, matches) {
			continue
		}
		if All(slices, func(slice []T) bool { return Any(slice, matches) }) {
			result = append(result, value)
		}
	}
	return result
}
