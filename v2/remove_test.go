package pie_test

import (
	"reflect"
	"testing"

	"github.com/elliotchance/pie/v2"
)

func TestRemove(t *testing.T) {
	input := []string{"a", "b", "c", "a", "b", "d"}
	values := []string{"a", "c", "c", "x"}
	got := pie.Remove(input, values...)
	if !reflect.DeepEqual(got, []string{"b", "b", "d"}) {
		t.Fatalf("got %v", got)
	}
	if !reflect.DeepEqual(input, []string{"a", "b", "c", "a", "b", "d"}) ||
		!reflect.DeepEqual(values, []string{"a", "c", "c", "x"}) {
		t.Fatalf("inputs changed to %v and %v", input, values)
	}
}

func TestRemoveEmpty(t *testing.T) {
	if pie.Remove([]int(nil), 1) != nil || pie.Remove([]int{1, 1}, 1) != nil {
		t.Fatal("expected nil when no elements remain")
	}
	if got := pie.Remove([]int{2, 1}); !reflect.DeepEqual(got, []int{2, 1}) {
		t.Fatalf("removing no values returned %v", got)
	}
}

func TestRemoveChain(t *testing.T) {
	if got := pie.OfOrdered([]string{"1", "2"}).Remove("1", "3").Result; !reflect.DeepEqual(got, []string{"2"}) {
		t.Fatalf("got %v", got)
	}
	if got := pie.OfNumeric([]int{1, 2, 3}).Remove(2).Sum(); got != 4 {
		t.Fatalf("got sum %d, want 4", got)
	}
}
