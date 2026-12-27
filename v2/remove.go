package pie

// Remove returns a slice without any occurrences of the given values.
// It preserves the order and duplicates of the remaining elements.
// With no values, Remove returns the original slice.
func Remove[T comparable](ss []T, values ...T) []T {
	if len(values) == 0 {
		return ss
	}

	excluded := make(map[T]struct{}, len(values))
	for _, value := range values {
		excluded[value] = struct{}{}
	}

	return FilterNot(ss, func(value T) bool {
		_, found := excluded[value]
		return found
	})
}
