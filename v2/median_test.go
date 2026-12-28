package pie_test

import (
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
