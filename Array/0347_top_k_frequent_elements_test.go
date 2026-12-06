package array

import (
	"reflect"
	"sort"
	"testing"
)

func TestTopKFrequent(t *testing.T) {
	tests := []struct {
		name string
		nums []int
		k    int
		want []int
	}{
		{
			name: "Example 1: [1, 1, 1, 2, 2, 3], k = 2",
			nums: []int{1, 1, 1, 2, 2, 3},
			k:    2,
			want: []int{1, 2},
		},
		{
			name: "Example 2: single element [1], k = 1",
			nums: []int{1},
			k:    1,
			want: []int{1},
		},
		{
			name: "Negative numbers and ties broken by k count",
			nums: []int{-1, -1, -2, -2, -2, 3},
			k:    2,
			want: []int{-2, -1},
		},
		{
			name: "All elements have frequency 1",
			nums: []int{4, 1, 9},
			k:    3,
			want: []int{1, 4, 9},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := topKFrequent(tt.nums, tt.k)
			sort.Ints(got)
			want := make([]int, len(tt.want))
			copy(want, tt.want)
			sort.Ints(want)
			if !reflect.DeepEqual(got, want) {
				t.Errorf("topKFrequent(%v, %d) = %v; want %v", tt.nums, tt.k, got, want)
			}
		})
	}
}
