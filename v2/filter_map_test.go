package pie_test

import (
	"reflect"
	"strconv"
	"testing"

	"github.com/elliotchance/pie/v2"
)

func TestFilterMap(t *testing.T) {
	calls := 0
	got := pie.FilterMap([]string{"7", "bad", "0", "7"}, func(s string) (int, bool) {
		calls++
		n, err := strconv.Atoi(s)
		return n, err == nil
	})
	if calls != 4 || !reflect.DeepEqual(got, []int{7, 0, 7}) {
		t.Fatalf("got %v after %d calls", got, calls)
	}
}

func TestFilterMapNoMatches(t *testing.T) {
	for _, input := range [][]int{nil, {}, {1, 2}} {
		got := pie.FilterMap(input, func(n int) (int, bool) { return n, false })
		if got != nil {
			t.Fatalf("expected nil for %v, got %v", input, got)
		}
	}
}

func TestFilterMapChain(t *testing.T) {
	input := []int{1, 2, 3}
	doubleOdd := func(n int) (int, bool) { return 2 * n, n%2 != 0 }
	got := pie.Of(input).FilterMap(doubleOdd).Result
	if !reflect.DeepEqual(got, []int{2, 6}) || !reflect.DeepEqual(input, []int{1, 2, 3}) {
		t.Fatalf("got %v, input is now %v", got, input)
	}
}
