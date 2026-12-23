package pie

import "sort"

// Removes elements at indices in idx from input slice, returns resulting slice.
// Out-of-bounds indices and repeated indices are skipped.
func Delete[T any](ss []T, idx ...int) []T {
	// short path O(n)
	if len(idx) == 1 {
		i := idx[0]

		if i < 0 || i >= len(ss) {
			return ss
		}
		ss2 := make([]T, 0, len(ss)-1)
		ss2 = append(ss2, ss[:i]...)
		return append(ss2, ss[i+1:]...)
	}

	// long path O(mLog(m) + n)
	idx = append([]int(nil), idx...)
	sort.Ints(idx)

	ss2 := make([]T, 0, len(ss))

	prev := 0
	for _, i := range idx {
		if i < prev || i >= len(ss) {
			continue
		}
		// Copy by consecutive chunks instead of one by one
		ss2 = append(ss2, ss[prev:i]...)
		prev = i + 1
	}
	ss2 = append(ss2, ss[prev:]...)

	return ss2
}
