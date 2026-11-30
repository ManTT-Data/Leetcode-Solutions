package dynamicprogramming

import "testing"

func TestLengthOfLIS(t *testing.T) {
	tests := []struct {
		name string
		nums []int
		want int
	}{
		{
			name: "Example 1: [10, 9, 2, 5, 3, 7, 101, 18]",
			nums: []int{10, 9, 2, 5, 3, 7, 101, 18},
			want: 4,
		},
		{
			name: "Example 2: [0, 1, 0, 3, 2, 3]",
			nums: []int{0, 1, 0, 3, 2, 3},
			want: 4,
		},
		{
			name: "Example 3: all equal [7, 7, 7, 7, 7, 7, 7]",
			nums: []int{7, 7, 7, 7, 7, 7, 7},
			want: 1,
		},
		{
			name: "Strictly decreasing",
			nums: []int{5, 4, 3, 2, 1},
			want: 1,
		},
		{
			name: "Single element",
			nums: []int{42},
			want: 1,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := lengthOfLIS(tt.nums)
			if got != tt.want {
				t.Errorf("lengthOfLIS(%v) = %d; want %d", tt.nums, got, tt.want)
			}
		})
	}
}
