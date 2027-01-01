package pie

import (
	"fmt"
	"strings"
)

// Join formats each element with %v and joins the results with glue.
func Join[T any](ss []T, glue string) (s string) {
	parts := make([]string, len(ss))
	for i, element := range ss {
		parts[i] = fmt.Sprintf("%v", element)
	}

	return strings.Join(parts, glue)
}
