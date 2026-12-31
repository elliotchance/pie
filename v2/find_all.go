package pie

// FindAll returns the indices of all elements equal to lookingFor, in input
// order. If no elements match, it returns nil.
//
// Pointers are compared by address.
func FindAll[T comparable](ss []T, lookingFor T) []int {
	return FindAllUsing(ss, func(value T) bool {
		return value == lookingFor
	})
}
