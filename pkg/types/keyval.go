package types

type KeyValInt struct {
	Key string
	Val int
}

type SortedInt []KeyValInt

func (a SortedInt) Len() int {
	return len(a)
}
func (a SortedInt) Less(i, j int) bool {
	return a[i].Val < a[j].Val
}
func (a SortedInt) Swap(i, j int) {
	a[i], a[j] = a[j], a[i]
}

func (a SortedInt) ToMap() map[string]int {
	result := make(map[string]int, len(a))
	for _, item := range a {
		result[item.Key] = item.Val
	}
	return result
}
