package binarysearch

import (
	"reflect"
	"testing"
)

func TestSearchRange(t *testing.T) {
	tests := []struct {
		name   string
		nums   []int
		target int
		want   []int
	}{
		{
			name:   "Example 1: [5, 7, 7, 8, 8, 10], target 8",
			nums:   []int{5, 7, 7, 8, 8, 10},
			target: 8,
			want:   []int{3, 4},
		},
		{
			name:   "Example 2: target not found",
			nums:   []int{5, 7, 7, 8, 8, 10},
			target: 6,
			want:   []int{-1, -1},
		},
		{
			name:   "Example 3: empty array",
			nums:   []int{},
			target: 0,
			want:   []int{-1, -1},
		},
		{
			name:   "Single element matching",
			nums:   []int{1},
			target: 1,
			want:   []int{0, 0},
		},
		{
			name:   "All elements equal to target",
			nums:   []int{2, 2, 2, 2},
			target: 2,
			want:   []int{0, 3},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := searchRange(tt.nums, tt.target)
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("searchRange(%v, %d) = %v; want %v", tt.nums, tt.target, got, tt.want)
			}
		})
	}
}
