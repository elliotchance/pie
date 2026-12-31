package pie

// FindAllUsing calls fn once per element in input order and returns the
// indices for which fn returns true. If no elements match, it returns nil.
func FindAllUsing[T any](ss []T, fn func(value T) bool) (indices []int) {
	for idx, value := range ss {
		if fn(value) {
			indices = append(indices, idx)
		}
	}

	return
}
