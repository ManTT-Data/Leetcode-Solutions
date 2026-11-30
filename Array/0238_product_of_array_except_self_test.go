package array

import (
	"reflect"
	"testing"
)

func TestProductExceptSelf(t *testing.T) {
	tests := []struct {
		name string
		nums []int
		want []int
	}{
		{
			name: "Example 1: [1, 2, 3, 4]",
			nums: []int{1, 2, 3, 4},
			want: []int{24, 12, 8, 6},
		},
		{
			name: "Example 2: contains one zero [-1, 1, 0, -3, 3]",
			nums: []int{-1, 1, 0, -3, 3},
			want: []int{0, 0, 9, 0, 0},
		},
		{
			name: "Contains two zeros",
			nums: []int{0, 4, 0, 2},
			want: []int{0, 0, 0, 0},
		},
		{
			name: "Two elements",
			nums: []int{3, 5},
			want: []int{5, 3},
		},
		{
			name: "All negative numbers",
			nums: []int{-2, -3, -4},
			want: []int{12, 8, 6},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := productExceptSelf(tt.nums)
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("productExceptSelf(%v) = %v; want %v", tt.nums, got, tt.want)
			}
		})
	}
}
