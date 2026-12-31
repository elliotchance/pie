package pie_test

import (
	"testing"

	"github.com/elliotchance/pie/v2"
	"github.com/stretchr/testify/assert"
)

var findTests = []struct {
	ss          []float64
	lookingFor  float64
	first, last int
	all         []int
}{
	{nil, 1.5, -1, -1, nil},
	{[]float64{}, 1.5, -1, -1, nil},
	{[]float64{0.0, 1.5, 3.2}, 9.99, -1, -1, nil},
	{[]float64{1.5, 0.0, 3.2}, 1.5, 0, 0, []int{0}},
	{[]float64{0.0, 3.2, 1.5}, 1.5, 2, 2, []int{2}},
	{[]float64{0.0, 1.5, 3.2, 1.5, 4.7}, 1.5, 1, 3, []int{1, 3}},
	{[]float64{1.5, 1.5, 1.5}, 1.5, 0, 2, []int{0, 1, 2}},
}

func TestFindFirstAndFindLast(t *testing.T) {
	for _, test := range findTests {
		t.Run("", func(t *testing.T) {
			assert.Equal(t, test.first, pie.FindFirst(test.ss, test.lookingFor))
			assert.Equal(t, test.first, pie.OfOrdered(test.ss).FindFirst(test.lookingFor))
			assert.Equal(t, test.first, pie.OfNumeric(test.ss).FindFirst(test.lookingFor))

			assert.Equal(t, test.last, pie.FindLast(test.ss, test.lookingFor))
			assert.Equal(t, test.last, pie.OfOrdered(test.ss).FindLast(test.lookingFor))
			assert.Equal(t, test.last, pie.OfNumeric(test.ss).FindLast(test.lookingFor))
		})
	}
}

func TestFindLastUsing(t *testing.T) {
	for _, test := range findTests {
		t.Run("", func(t *testing.T) {
			// Only the elements from the end up to the match should be visited.
			visits := 0
			fn := func(value float64) bool {
				visits++
				return value == test.lookingFor
			}

			assert.Equal(t, test.last, pie.FindLastUsing(test.ss, fn))
			assert.Equal(t, len(test.ss)-pie.Max([]int{test.last, 0}), visits)
			assert.Equal(t, test.last, pie.Of(test.ss).FindLastUsing(fn))
			assert.Equal(t, test.last, pie.OfOrdered(test.ss).FindLastUsing(fn))
			assert.Equal(t, test.last, pie.OfNumeric(test.ss).FindLastUsing(fn))
		})
	}
}

func TestFindAll(t *testing.T) {
	for _, test := range findTests {
		t.Run("", func(t *testing.T) {
			assert.Equal(t, test.all, pie.FindAll(test.ss, test.lookingFor))
			assert.Equal(t, test.all, pie.OfOrdered(test.ss).FindAll(test.lookingFor))
			assert.Equal(t, test.all, pie.OfNumeric(test.ss).FindAll(test.lookingFor))

			visits := 0
			fn := func(value float64) bool {
				visits++
				return value == test.lookingFor
			}
			check := func(indices []int) {
				t.Helper()
				assert.Equal(t, test.all, indices)
				assert.Equal(t, len(test.ss), visits)
				visits = 0
			}

			check(pie.FindAllUsing(test.ss, fn))
			check(pie.Of(test.ss).FindAllUsing(fn))
			check(pie.OfOrdered(test.ss).FindAllUsing(fn))
			check(pie.OfNumeric(test.ss).FindAllUsing(fn))
		})
	}
}

func TestFindAllUsingSlices(t *testing.T) {
	ss := [][]int{{1}, {}, {2, 3}, {4}}
	var visited [][]int
	indices := pie.FindAllUsing(ss, func(value []int) bool {
		visited = append(visited, value)
		return len(value) == 1
	})

	assert.Equal(t, []int{0, 3}, indices)
	assert.Equal(t, ss, visited)
}

func TestFindAllPreservesInput(t *testing.T) {
	ss := []int{7, 2, 7}
	indices := pie.FindAll(ss, 7)
	if assert.Equal(t, []int{0, 2}, indices) {
		indices[0] = 9
	}
	assert.Equal(t, []int{7, 2, 7}, ss)
}
