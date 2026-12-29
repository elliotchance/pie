package pie

import (
	"math"

	"golang.org/x/exp/constraints"
)

// Median returns the value separating the higher half from the lower half of a
// data sample.
//
// Zero is returned if there are no elements in the slice.
//
// If the number of elements is even, then the ElementType mean of the two
// "median values" is returned.
func Median[T constraints.Integer | constraints.Float](ss []T) T {
	n := len(ss)
	if n == 0 {
		return 0
	}

	if n == 1 {
		return ss[0]
	}

	// This implementation aims at linear time O(n) on average.
	// It uses the same idea as QuickSort, but makes only 1 recursive
	// call instead of 2. See also Quickselect.

	work := make([]T, len(ss))
	copy(work, ss)

	limit1, limit2 := n/2, n/2+1
	if n%2 == 0 {
		limit1, limit2 = n/2-1, n/2+1
	}

	var rec func(a, b int)
	rec = func(a, b int) {
		if b-a <= 1 {
			return
		}
		ipivot := (a + b) / 2
		pivot := work[ipivot]
		work[a], work[ipivot] = work[ipivot], work[a]
		j := a
		k := b
		for j+1 < k {
			if work[j+1] < pivot {
				work[j+1], work[j] = work[j], work[j+1]
				j++
			} else {
				work[j+1], work[k-1] = work[k-1], work[j+1]
				k--
			}
		}
		// 1 or 0 recursive calls
		if j > limit1 {
			rec(a, j)
		}
		if j+1 < limit2 {
			rec(j+1, b)
		}
	}

	rec(0, len(work))

	if n%2 == 1 {
		return work[n/2]
	}
	// Average the two middle values without overflowing: a+b wraps
	// for large integers (and is +Inf for large floats), while
	// halving first loses precision for subnormal floats and
	// truncates each integer remainder separately, which is wrong
	// when the remainders have opposite signs.
	a, b := work[n/2-1], work[n/2] // a <= b
	if T(1)/2 != 0 {
		// Floats: only halve first if the sum overflows.
		if mean := (a + b) / 2; !math.IsInf(float64(mean), 0) {
			return mean
		}
		return a/2 + b/2
	}
	switch {
	case a >= 0:
		return a + (b-a)/2
	case b < 0:
		return b - (b-a)/2
	default: // opposite signs cannot overflow
		return (a + b) / 2
	}
}
