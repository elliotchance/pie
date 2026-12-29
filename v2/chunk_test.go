package pie

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

var chunkTests = []struct {
	ss          []int
	chunkLength int
	expected    [][]int
}{
	{nil, 1, [][]int{}},
	{[]int{}, 1, [][]int{}},
	{[]int{1, 2, 3}, 4, [][]int{{1, 2, 3}}},
	{[]int{1, 2, 3}, 3, [][]int{{1, 2, 3}}},
	{[]int{1, 2, 3}, 2, [][]int{{1, 2}, {3}}},
	{[]int{1, 2, 3}, 1, [][]int{{1}, {2}, {3}}},
}

func TestChunk(t *testing.T) {
	for _, test := range chunkTests {
		t.Run("", func(t *testing.T) {
			assert.Equal(t, test.expected, Chunk(test.ss, test.chunkLength))
		})
	}
}

func TestChunkAppendDoesNotOverwriteOtherChunks(t *testing.T) {
	ss := []int{1, 2, 3, 4, 5}
	chunks := Chunk(ss, 2)

	chunks[0] = append(chunks[0], 99)
	chunks[1] = append(chunks[1], 98)

	assert.Equal(t, []int{1, 2, 99}, chunks[0])
	assert.Equal(t, []int{3, 4, 98}, chunks[1])
	assert.Equal(t, []int{5}, chunks[2])
	assert.Equal(t, []int{1, 2, 3, 4, 5}, ss)
}

func TestChunkAppendDoesNotOverwriteInputCapacity(t *testing.T) {
	backing := []int{1, 2, 3, 4, 5}
	ss := backing[:3]

	for _, chunkLength := range []int{2, 4} {
		chunks := Chunk(ss, chunkLength)
		last := len(chunks) - 1
		chunks[last] = append(chunks[last], 99)
	}

	assert.Equal(t, []int{1, 2, 3, 4, 5}, backing)
}
