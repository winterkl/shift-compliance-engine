package slice_utils

import (
	"slices"
	"sort"
	"time"
)

func SplitByGaps(nums []int) [][]int {

	if len(nums) == 0 {
		return nil
	}

	sort.Ints(nums)

	var result [][]int
	current := []int{nums[0]}

	for i := 1; i < len(nums); i++ {
		if nums[i] == nums[i-1]+1 {
			// продолжаем текущий интервал
			current = append(current, nums[i])
		} else {
			// разрыв — сохраняем текущий интервал
			result = append(result, current)
			current = []int{nums[i]}
		}
	}

	// добавить последний интервал
	result = append(result, current)

	return result
}

func SliceFromMapKey[T comparable, D any](m map[T]D) []T {
	slice := make([]T, 0, len(m))
	for key := range m {
		slice = append(slice, key)
	}
	return slice
}

func SliceExclude[T comparable](slice1, slice2 []T) []T {
	toRemove := make(map[T]bool)
	for _, v := range slice2 {
		toRemove[v] = true
	}

	result := make([]T, 0, len(slice1))
	for _, v := range slice1 {
		if !toRemove[v] {
			result = append(result, v)
		}
	}
	return result
}

func ContainsSliceElem[T comparable](needle []T, items []T) bool {
	for ix := range needle {
		if slices.Contains(items, needle[ix]) {
			return true
		}
	}
	return false
}

func TimeMapToSlice(mapTime map[int64]time.Time) []time.Time {
	var sliceTime []time.Time

	for _, time := range mapTime {
		sliceTime = append(sliceTime, time)
	}

	sort.Slice(sliceTime, func(i, j int) bool {
		return sliceTime[i].Before(sliceTime[j])
	})

	return sliceTime
}

func DifferenceSlice[C comparable](a, b []C) []C {
	mb := make(map[C]struct{}, len(b))
	for _, x := range b {
		mb[x] = struct{}{}
	}
	var diff []C
	for _, x := range a {
		if _, found := mb[x]; !found {
			diff = append(diff, x)
		}
	}
	return diff
}

func SliceToMapKey[T comparable](s []T) map[T]struct{} {
	sliceMap := make(map[T]struct{}, len(s))
	for ix := range s {
		sliceMap[s[ix]] = struct{}{}
	}
	return sliceMap
}
