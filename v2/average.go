package pie

import "golang.org/x/exp/constraints"

// Average is the average of all of the elements, or zero if there are no
// elements.
func Average[T constraints.Integer | constraints.Float](ss []T) float64 {
	if len(ss) == 0 {
		return 0
	}

	// Sum in float64, not in T, so that the sum of small integer types does
	// not wrap around before it is divided.
	var sum float64
	for _, s := range ss {
		sum += float64(s)
	}

	return sum / float64(len(ss))
}
