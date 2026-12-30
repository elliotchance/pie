package pie_test

import (
	"github.com/elliotchance/pie/v2"
	"github.com/stretchr/testify/assert"
	"testing"
)

var statsTests = []struct {
	ss                     []float64
	min, max, sum, product float64
	len                    int
	mode                   []float64
	average                float64
}{
	{
		nil,
		0,
		0,
		0,
		0,
		0,
		nil,
		0,
	},
	{
		[]float64{},
		0,
		0,
		0,
		0,
		0,
		[]float64{},
		0,
	},
	{
		[]float64{1.5},
		1.5,
		1.5,
		1.5,
		1.5,
		1,
		[]float64{1.5},
		1.5,
	},
	{
		[]float64{2.2, 3.1, 5.1, 1.9},
		1.9,
		5.1,
		12.3,
		66.0858,
		4,
		[]float64{2.2, 3.1, 5.1, 1.9},
		3.075,
	},
}

func TestAverage(t *testing.T) {
	for _, test := range statsTests {
		t.Run("", func(t *testing.T) {
			assert.Equal(t, test.average, pie.Average(test.ss))
		})
	}
}

func TestAverage_doesNotOverflowTheElementType(t *testing.T) {
	assert.Equal(t, 200.0, pie.Average([]uint8{200, 200}))
	assert.Equal(t, 100.0, pie.Average([]int8{100, 100}))
	assert.Equal(t, -100.0, pie.Average([]int8{-100, -100}))
	assert.Equal(t, 2000000000.0, pie.Average([]int32{2000000000, 2000000000}))
	assert.Equal(t, float64(1<<62), pie.Average([]int64{1 << 62, 1 << 62, 1 << 62}))
	// The sum of these two float32 values is above math.MaxFloat32.
	assert.Equal(t, float64(float32(3e38)), pie.Average([]float32{3e38, 3e38}))
	assert.Equal(t, 150.0, pie.Average([]uint8{100, 200}))
	assert.Equal(t, 1.5, pie.Average([]uint16{1, 2}))
}
