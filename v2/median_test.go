package pie_test

import (
	"math"

	"github.com/elliotchance/pie/v2"
	"github.com/stretchr/testify/assert"
	"testing"
)

func TestMedian(t *testing.T) {
	assert.Equal(t, 0.0, pie.Median([]float64{}))
	assert.Equal(t, 12.3, pie.Median([]float64{12.3}))
	assert.Equal(t, 8.4, pie.Median([]float64{12.3, 4.5}))
	assert.Equal(t, 4.5, pie.Median([]float64{2.1, 12.3, 4.5}))
}

func TestMedianEvenOverflow(t *testing.T) {
	// The mean of the two middle values must not overflow.
	assert.Equal(t, int64(9223372036854775807), pie.Median([]int64{9223372036854775807, 9223372036854775807}))
	assert.Equal(t, int64(9223372036854775806), pie.Median([]int64{9223372036854775806, 9223372036854775807}))
	assert.Equal(t, int64(-9223372036854775808), pie.Median([]int64{-9223372036854775808, -9223372036854775808}))
	assert.Equal(t, uint64(18446744073709551615), pie.Median([]uint64{18446744073709551615, 18446744073709551615}))
	assert.Equal(t, 1e308, pie.Median([]float64{1e308, 1e308}))
	assert.Equal(t, 1, pie.Median([]int{1, 1}))
	assert.Equal(t, -1, pie.Median([]int{-3, 0}))
}

func TestMedianEvenOppositeSignsAndSubnormal(t *testing.T) {
	assert.Equal(t, 0, pie.Median([]int{-1, 2}))
	assert.Equal(t, 1, pie.Median([]int{-1, 4}))
	assert.Equal(t, 0, pie.Median([]int{-4, 3}))
	assert.Equal(t, int64(0), pie.Median([]int64{math.MinInt64, math.MaxInt64}))
	assert.Equal(t, 5e-324, pie.Median([]float64{5e-324, 5e-324}))

	// Exhaustively compare every int8 pair with the exact average,
	// truncated toward zero.
	for a := -128; a <= 127; a++ {
		for b := -128; b <= 127; b++ {
			want := int8((int16(a) + int16(b)) / 2)
			assert.Equal(t, want, pie.Median([]int8{int8(a), int8(b)}),
				"Median([%d, %d])", a, b)
		}
	}
}
