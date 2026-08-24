package slice_utils

import (
	"sort"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

func TestSplitByGaps(t *testing.T) {
	tests := []struct {
		name string
		nums []int
		want [][]int
	}{
		{
			name: "empty slice",
			nums: []int{},
			want: nil,
		},
		{
			name: "single element",
			nums: []int{5},
			want: [][]int{
				{5},
			},
		},
		{
			name: "no gaps",
			nums: []int{1, 2, 3, 4},
			want: [][]int{
				{1, 2, 3, 4},
			},
		},
		{
			name: "one gap",
			nums: []int{1, 2, 4, 5},
			want: [][]int{
				{1, 2},
				{4, 5},
			},
		},
		{
			name: "multiple gaps",
			nums: []int{1, 2, 3, 5, 7, 8, 12, 13, 14},
			want: [][]int{
				{1, 2, 3},
				{5},
				{7, 8},
				{12, 13, 14},
			},
		},
		{
			name: "unsorted slice",
			nums: []int{5, 1, 2, 4, 3},
			want: [][]int{
				{1, 2, 3, 4, 5},
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.want, SplitByGaps(tt.nums))
		})
	}
}

func TestSliceFromMapKey(t *testing.T) {

	t.Run("Integer map", func(t *testing.T) {

		m := map[int]string{
			1: "slice1",
			2: "slice2",
			3: "c",
		}
		want := []int{1, 2, 3}

		got := SliceFromMapKey(m)
		sort.Ints(got)

		assert.Len(t, got, 3)
		assert.Equal(t, want, got)
	})

	t.Run("String map", func(t *testing.T) {

		m := map[string]int{
			"x": 1,
			"y": 2,
			"z": 3,
		}
		want := []string{"x", "y", "z"}

		got := SliceFromMapKey(m)
		sort.Strings(got)

		assert.Len(t, got, 3)
		assert.Equal(t, want, got)
	})

	t.Run("Empty map", func(t *testing.T) {

		m := map[string]int{}
		got := SliceFromMapKey(m)

		assert.Empty(t, got)
	})
}

func TestSliceExclude(t *testing.T) {

	tests := []struct {
		name   string
		slice1 []int
		slice2 []int
		want   []int
	}{
		{
			name:   "Exclude some elements",
			slice1: []int{1, 2, 3, 4, 5},
			slice2: []int{2, 4},
			want:   []int{1, 3, 5},
		},
		{
			name:   "Exclude nothing",
			slice1: []int{1, 2, 3},
			slice2: []int{4, 5},
			want:   []int{1, 2, 3},
		},
		{
			name:   "Exclude all",
			slice1: []int{1, 2, 3},
			slice2: []int{1, 2, 3},
			want:   []int{},
		},
		{
			name:   "Empty source",
			slice1: []int{},
			slice2: []int{1, 2},
			want:   []int{},
		},
		{
			name:   "Empty exclusion list",
			slice1: []int{1, 2, 3},
			slice2: []int{},
			want:   []int{1, 2, 3},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := SliceExclude(tt.slice1, tt.slice2)
			assert.Equal(t, tt.want, got)
		})
	}
}

func TestContainsSliceElem(t *testing.T) {

	tests := []struct {
		name   string
		needle []int
		items  []int
		want   bool
	}{
		{
			name:   "Needle fully in items",
			needle: []int{1, 2},
			items:  []int{1, 2, 3, 4},
			want:   true,
		},
		{
			name:   "Only one needle element in items",
			needle: []int{5, 6},
			items:  []int{1, 2, 5},
			want:   true,
		},
		{
			name:   "No needle element in items",
			needle: []int{7, 8},
			items:  []int{1, 2, 3},
			want:   false,
		},
		{
			name:   "Empty needle",
			needle: []int{},
			items:  []int{1, 2, 3},
			want:   false,
		},
		{
			name:   "Empty items",
			needle: []int{1},
			items:  []int{},
			want:   false,
		},
		{
			name:   "Both empty",
			needle: []int{},
			items:  []int{},
			want:   false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := ContainsSliceElem(tt.needle, tt.items)
			assert.Equal(t, tt.want, got)
		})
	}
}

func TestTimeMapToSlice(t *testing.T) {

	t1 := time.Date(2024, time.January, 1, 0, 0, 0, 0, time.UTC)
	t2 := time.Date(2024, time.January, 2, 0, 0, 0, 0, time.UTC)
	t3 := time.Date(2024, time.January, 3, 0, 0, 0, 0, time.UTC)

	t.Run("Sorted result", func(t *testing.T) {

		m := map[int64]time.Time{
			3: t3,
			1: t1,
			2: t2,
		}
		want := []time.Time{t1, t2, t3}

		got := TimeMapToSlice(m)
		assert.Equal(t, want, got)
	})

	t.Run("Empty map", func(t *testing.T) {

		m := map[int64]time.Time{}

		got := TimeMapToSlice(m)
		assert.Empty(t, got)
	})

	t.Run("Single element", func(t *testing.T) {

		m := map[int64]time.Time{
			1: t1,
		}
		want := []time.Time{t1}

		got := TimeMapToSlice(m)
		assert.Equal(t, want, got)
	})
}

func TestDifferenceSlice(t *testing.T) {

	tests := []struct {
		name   string
		slice1 []int
		slice2 []int
		want   []int
	}{
		{
			name:   "Elements in slice1 but not in slice2",
			slice1: []int{1, 2, 3, 4, 5},
			slice2: []int{2, 4},
			want:   []int{1, 3, 5},
		},
		{
			name:   "No difference",
			slice1: []int{1, 2, 3},
			slice2: []int{1, 2, 3},
			want:   nil,
		},
		{
			name:   "All elements differ",
			slice1: []int{1, 2, 3},
			slice2: []int{4, 5, 6},
			want:   []int{1, 2, 3},
		},
		{
			name:   "Empty slice1",
			slice1: []int{},
			slice2: []int{1, 2},
			want:   nil,
		},
		{
			name:   "Empty slice2",
			slice1: []int{1, 2, 3},
			slice2: []int{},
			want:   []int{1, 2, 3},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := DifferenceSlice(tt.slice1, tt.slice2)
			assert.Equal(t, tt.want, got)
		})
	}
}

func TestSliceToMapKey(t *testing.T) {

	t.Run("Int slice", func(t *testing.T) {

		s := []int{1, 2, 3}
		got := SliceToMapKey(s)

		assert.Len(t, got, 3)

		assert.Contains(t, got, 1)
		assert.Contains(t, got, 2)
		assert.Contains(t, got, 3)
	})

	t.Run("String slice", func(t *testing.T) {

		s := []string{"a", "b", "c"}
		got := SliceToMapKey(s)

		assert.Len(t, got, 3)

		assert.Contains(t, got, "a")
		assert.Contains(t, got, "b")
		assert.Contains(t, got, "c")
	})

	t.Run("Empty slice", func(t *testing.T) {

		var s []int
		got := SliceToMapKey(s)

		assert.Empty(t, got)
	})

	t.Run("Duplicates - map deduplicates", func(t *testing.T) {

		s := []int{1, 1, 2, 2, 3}
		got := SliceToMapKey(s)

		assert.Len(t, got, 3)

		assert.Contains(t, got, 1)
		assert.Contains(t, got, 2)
		assert.Contains(t, got, 3)
	})
}
