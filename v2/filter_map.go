package pie

// FilterMap calls fn once per element and returns the transformed values for
// which fn returns true, in input order. If no values are kept it returns nil.
func FilterMap[T, U any](ss []T, fn func(T) (U, bool)) (result []U) {
	for _, s := range ss {
		if value, keep := fn(s); keep {
			result = append(result, value)
		}
	}

	return
}
