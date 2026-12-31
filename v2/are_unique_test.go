package pie_test

import (
	"github.com/elliotchance/pie/v2"
	"github.com/stretchr/testify/assert"
	"testing"
)

var uniqueTests = []struct {
	ss        []float64
	unique    []float64
	areUnique bool
}{
	{
		nil,
		nil,
		true,
	},
	{
		[]float64{},
		[]float64{},
		true,
	},
	{
		[]float64{789},
		[]float64{789},
		true,
	},
	{
		[]float64{12.789, -13.2, 12.789},
		[]float64{-13.2, 12.789},
		false,
	},
	{
		[]float64{12.789, -13.2, 1.234e6, 789},
		[]float64{-13.2, 12.789, 789, 1.234e6},
		true,
	},
}

func TestAreUnique(t *testing.T) {
	for _, test := range uniqueTests {
		t.Run("", func(t *testing.T) {
			assert.Equal(t, test.areUnique, pie.AreUnique(test.ss))
		})
	}
}

func BenchmarkAreUnique(b *testing.B) {
	ids := make([]int, 256)
	for i := range ids {
		ids[i] = i
	}
	for _, tc := range []struct {
		name string
		last int
	}{
		{"all distinct", 255},
		{"duplicate at end", 0},
	} {
		ids[255] = tc.last
		b.Run(tc.name, func(b *testing.B) {
			for i := 0; i < b.N; i++ {
				if pie.AreUnique(ids) != (tc.last == 255) {
					b.Fatal("unexpected result")
				}
			}
		})
	}
}
