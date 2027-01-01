package pie_test

import (
	"github.com/elliotchance/pie/v2"
	"github.com/stretchr/testify/assert"
	"testing"
)

func TestJoin(t *testing.T) {
	assert.Equal(t, "", pie.Join([]float64(nil), "a"))
	assert.Equal(t, "", pie.Join([]float64{}, "a"))
	var f1, f2 float64 = 0.1, 20000000000000000
	assert.Equal(t, "0.1;2e+16", pie.Join([]float64{f1, f2}, ";"))
}

type joinLabel struct {
	text string
}

func (l joinLabel) String() string {
	return l.text
}

func TestJoinAny(t *testing.T) {
	assert.Equal(t, "red/blue", pie.Join([]joinLabel{{"red"}, {"blue"}}, "/"))
	assert.Equal(t, "true,false", pie.Join([]bool{true, false}, ","))
	assert.Equal(t, "[1 2] [3]", pie.Of([][]int{{1, 2}, {3}}).Join(" "))
}
