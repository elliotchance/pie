package pie_test

import (
	"bytes"
	"reflect"
	"strings"
	"testing"

	"github.com/elliotchance/pie/v2"
)

func TestIntersectUsing(t *testing.T) {
	first := []string{"RED", "blue", "red", "green", "Blue", "yellow"}
	second := []string{"Blue", "Red", "RED", "yellow"}
	third := []string{"green", "red", "blue"}
	want := []string{"RED", "blue"}

	got := pie.IntersectUsing(first, strings.EqualFold, second, third)
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("IntersectUsing returned %v, want %v", got, want)
	}
	got[0] = "changed"
	if first[0] != "RED" {
		t.Fatal("result shares storage with the first slice")
	}
}

func TestIntersectUsingEmptyResult(t *testing.T) {
	first := []string{"red", "blue"}
	for _, slices := range [][][]string{
		nil,
		{},
		{nil},
		{{"red"}, {"blue"}},
	} {
		if got := pie.IntersectUsing(first, strings.EqualFold, slices...); got != nil {
			t.Errorf("IntersectUsing with %v returned %v, want nil", slices, got)
		}
	}
}

func TestOfIntersectUsing(t *testing.T) {
	first := [][]byte{{1}, {2}, {1}}
	second := [][]byte{{3}, {1}}
	got := pie.Of(first).IntersectUsing(bytes.Equal, second).Result
	want := [][]byte{{1}}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("Of.IntersectUsing returned %v, want %v", got, want)
	}
}
