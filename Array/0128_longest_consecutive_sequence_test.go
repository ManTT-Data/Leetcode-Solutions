package array

import "testing"

func TestLongestConsecutive(t *testing.T) {
	tests := []struct {
		name string
		nums []int
		want int
	}{
		{
			name: "Example 1: [100, 4, 200, 1, 3, 2]",
			nums: []int{100, 4, 200, 1, 3, 2},
			want: 4,
		},
		{
			name: "Example 2: [0, 3, 7, 2, 5, 8, 4, 6, 0, 1]",
			nums: []int{0, 3, 7, 2, 5, 8, 4, 6, 0, 1},
			want: 9,
		},
		{
			name: "Empty slice",
			nums: []int{},
			want: 0,
		},
		{
			name: "Negative numbers and duplicates",
			nums: []int{-2, -3, -1, 0, -1, 5, 6},
			want: 4,
		},
		{
			name: "Single element",
			nums: []int{10},
			want: 1,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := longestConsecutive(tt.nums)
			if got != tt.want {
				t.Errorf("longestConsecutive(%v) = %d; want %d", tt.nums, got, tt.want)
			}
		})
	}
}
