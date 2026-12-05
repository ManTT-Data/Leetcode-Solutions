package array

import "testing"

func TestSubarraySum(t *testing.T) {
	tests := []struct {
		name string
		nums []int
		k    int
		want int
	}{
		{
			name: "Example 1: [1, 1, 1], k = 2",
			nums: []int{1, 1, 1},
			k:    2,
			want: 2,
		},
		{
			name: "Example 2: [1, 2, 3], k = 3",
			nums: []int{1, 2, 3},
			k:    3,
			want: 2,
		},
		{
			name: "Contains negative numbers and zeros",
			nums: []int{1, -1, 0},
			k:    0,
			want: 3,
		},
		{
			name: "Single element not matching",
			nums: []int{5},
			k:    3,
			want: 0,
		},
		{
			name: "Multiple overlapping subarrays with negatives",
			nums: []int{3, 4, 7, 2, -3, 1, 4, 2},
			k:    7,
			want: 4,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := subarraySum(tt.nums, tt.k)
			if got != tt.want {
				t.Errorf("subarraySum(%v, %d) = %d; want %d", tt.nums, tt.k, got, tt.want)
			}
		})
	}
}
