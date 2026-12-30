package pie_test

import (
	"github.com/elliotchance/pie/v2"
	"github.com/stretchr/testify/assert"
	"testing"
)

func TestStddev(t *testing.T) {
	assert.Equal(t, 0.0, pie.Stddev([]float64{}))
	assert.Equal(t, 0.0, pie.Stddev([]float64{1}))
	assert.Equal(t, 4.8587389053127765, pie.Stddev([]float64{10.0, 12.5, 23.3, 23.1, 16.5, 23.1, 21.2, 16.4}))
}

func TestStddev_doesNotOverflowTheElementType(t *testing.T) {
	// The mean of 200, 200 and 10 is 136.67, so the deviation is the same as for any type that holds them.
	assert.Equal(t, pie.Stddev([]float64{200, 200, 10}), pie.Stddev([]uint8{200, 200, 10}))
	assert.Equal(t, 0.0, pie.Stddev([]int8{100, 100, 100}))
	assert.Equal(t, 0.0, pie.Stddev([]int32{2000000000, 2000000000}))
}
