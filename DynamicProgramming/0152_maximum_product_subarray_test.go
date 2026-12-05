package dynamicprogramming

import "testing"

func TestMaxProduct(t *testing.T) {
	tests := []struct {
		name string
		nums []int
		want int
	}{
		{
			name: "Example 1: [2, 3, -2, 4]",
			nums: []int{2, 3, -2, 4},
			want: 6,
		},
		{
			name: "Example 2: [-2, 0, -1]",
			nums: []int{-2, 0, -1},
			want: 0,
		},
		{
			name: "Two negatives flip product positive: [-2, 3, -4]",
			nums: []int{-2, 3, -4},
			want: 24,
		},
		{
			name: "Single negative element",
			nums: []int{-5},
			want: -5,
		},
		{
			name: "Zero splits subarrays: [0, 2, -3, -4, 0, 5]",
			nums: []int{0, 2, -3, -4, 0, 5},
			want: 24,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := maxProduct(tt.nums)
			if got != tt.want {
				t.Errorf("maxProduct(%v) = %d; want %d", tt.nums, got, tt.want)
			}
		})
	}
}
