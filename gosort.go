// Timur Abdullaev 251ADB075
// Resources used: Claude https://claude.ai/chat/5ab9cc26-9a3a-451c-bb94-996b6aa748a3

package main

import (
	"fmt"
	"math"
	"strconv"
	"strings"
	"sync"
)

const (
	StudentName    = "Timur"
	StudentSurname = "Abdullaev"
	StudentID      = "251ADB075"
)

// Ai used for running files and checking results
// ChunkCount returns how many chunks n numbers are split into:
// ceil(sqrt(n)), but never fewer than 4.                              (grade 4)
func ChunkCount(n int) int {
	if n <= 16 {
		return 4
	}
	return int(math.Ceil(math.Sqrt(float64(n))))
}

// Ai used for running files and checking results
// SplitChunks splits nums into exactly k chunks, keeping the original order.
// Chunk sizes differ by at most 1, and the larger chunks come first.  (grade 5)
func SplitChunks(nums []int, k int) [][]int {
	// TODO
	if k <= 0 {
		return nil
	}
	n := len(nums)
	base := n / k
	rem := n % k

	chunks := make([][]int, k)
	start := 0
	for i := 0; i < k; i++ {
		size := base
		if i < rem {
			size++
		}
		if size == 0 {
			chunks[i] = []int{}
		} else {
			end := start + size
			chunks[i] = nums[start:end:end]
			start = end
		}
	}
	return chunks
}

// AI (Claude): prompt "what should I write for grade 6"
// I used the skeleton and hints; the loop conditions and appends are my own
// MergeTwo merges two sorted slices into one new sorted slice.        (grade 6)
func MergeTwo(a, b []int) []int {
	result := make([]int, 0, len(a)+len(b)) // new slice, so a and b are never touched
	i, j := 0, 0

	for i < len(a) && j < len(b) {
		if a[i] <= b[j] {
			result = append(result, a[i])
			i++
		} else {
			result = append(result, b[j])
			j++
		}
	}

	result = append(result, a[i:]...)
	result = append(result, b[j:]...)
	return result
}

// AI (Claude): prompt "now grade 7" and "here grade 7" (fix of my loop)
// Ai used for fixed version and fixing some bugs
// MergeAll merges any number of sorted chunks into one sorted slice.  (grade 7)
func MergeAll(chunks [][]int) []int {
	var result []int

	for _, chunk := range chunks { //Ai
		result = MergeTwo(result, chunk) //Ai
	}

	return result
}

// AI (Claude): prompt "now grade 8" (WaitGroup skeleton and hints)
// SortChunks calls sortFn on every chunk, each in its own goroutine,
// and returns only after all of them have finished.                   (grade 8)
func SortChunks(chunks [][]int, sortFn func([]int)) {
	var wg sync.WaitGroup

	for _, chunk := range chunks {
		wg.Add(1)
		go func(c []int) {
			defer wg.Done()
			sortFn(c)
		}(chunk)
	}

	wg.Wait()
}

// // AI (Claude): prompt "check" on my ConcurrentSort
// ConcurrentSort returns a new sorted slice with the numbers from nums,
// using ChunkCount, SplitChunks, SortChunks (with SortChunk) and MergeAll.
// nums itself must not change.                                        (grade 9)
func ConcurrentSort(nums []int) []int {
	copied := make([]int, len(nums))
	copy(copied, nums) // fix 1: fill the copy with the numbers

	k := ChunkCount(len(copied))
	chunks := SplitChunks(copied, k) // fix 2: split the copy, not nums
	SortChunks(chunks, SortChunk)

	return MergeAll(chunks) // fix 3: return the merged result
}

// Ai used for running files and checking results and fixing some bugs
// ParseNumbers reads one integer per line from text. Blank lines are
// skipped. An invalid line returns an error that names its line number. (grade 10)
func ParseNumbers(text string) ([]int, error) {
	var nums []int

	lines := strings.Split(text, "\n")

	for i, line := range lines {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}

		n, err := strconv.Atoi(line)
		if err != nil {
			return nil, fmt.Errorf("line %d: invalid integer %q", i+1, line)
		}

		nums = append(nums, n)
	}

	return nums, nil
}
