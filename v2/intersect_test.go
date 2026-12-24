package pie_test

import (
	"github.com/elliotchance/pie/v2"
	"github.com/stretchr/testify/assert"
	"testing"
)

var intersectTests = []struct {
	ss       []float64
	params   [][]float64
	expected []float64
}{
	{
		nil,
		nil,
		nil,
	},
	{
		[]float64{1.2, 3.2},
		nil,
		nil,
	},
	{
		nil,
		[][]float64{{1.2, 3.2, 5.5}, {5.5, 1.2}},
		nil,
	},
	{
		[]float64{1.2, 3.2},
		[][]float64{{1.2}, {3.2}},
		nil,
	},
	{
		[]float64{1.2, 3.2},
		[][]float64{{1.2}},
		[]float64{1.2},
	},
	{
		[]float64{1.2, 3.2},
		[][]float64{{1.2, 3.2, 5.5}, {5.5, 1.2}},
		[]float64{1.2},
	},
}

func TestIntersectDuplicates(t *testing.T) {
	assert.ElementsMatch(t, []int{2, 3}, pie.Intersect(
		[]int{1, 1, 2, 3, 4},
		[]int{1, 1, 2, 2, 3},
		[]int{2, 3, 4, 4},
	))
	assert.Nil(t, pie.Intersect([]int{1, 2}, []int{1, 2}, []int{}))
}

func BenchmarkIntersect(b *testing.B) {
	left, right := make([]int, 10000), make([]int, 10000)
	for i := range left {
		left[i], right[i] = i, i+5000
	}
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		if len(pie.Intersect(left, right)) != 5000 {
			b.Fatal("incorrect intersection")
		}
	}
}

func TestIntersect(t *testing.T) {
	for _, test := range intersectTests {
		t.Run("", func(t *testing.T) {
			assert.Equal(t, test.expected, pie.Intersect(test.ss, test.params...))
		})
	}
}
