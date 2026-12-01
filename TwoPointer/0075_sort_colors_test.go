package twopointer

import (
	"reflect"
	"testing"
)

func TestSortColors(t *testing.T) {
	tests := []struct {
		name string
		nums []int
		want []int
	}{
		{
			name: "Example 1: [2, 0, 2, 1, 1, 0]",
			nums: []int{2, 0, 2, 1, 1, 0},
			want: []int{0, 0, 1, 1, 2, 2},
		},
		{
			name: "Example 2: [2, 0, 1]",
			nums: []int{2, 0, 1},
			want: []int{0, 1, 2},
		},
		{
			name: "Already sorted",
			nums: []int{0, 0, 1, 1, 2, 2},
			want: []int{0, 0, 1, 1, 2, 2},
		},
		{
			name: "Reverse sorted",
			nums: []int{2, 2, 1, 1, 0, 0},
			want: []int{0, 0, 1, 1, 2, 2},
		},
		{
			name: "Single element",
			nums: []int{1},
			want: []int{1},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := make([]int, len(tt.nums))
			copy(got, tt.nums)
			sortColors(got)
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("sortColors(%v) = %v; want %v", tt.nums, got, tt.want)
			}
		})
	}
}
