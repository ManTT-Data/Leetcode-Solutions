package greedy

import "testing"

func TestJump(t *testing.T) {
	tests := []struct {
		name string
		nums []int
		want int
	}{
		{
			name: "Example 1: [2, 3, 1, 1, 4]",
			nums: []int{2, 3, 1, 1, 4},
			want: 2,
		},
		{
			name: "Example 2: [2, 3, 0, 1, 4]",
			nums: []int{2, 3, 0, 1, 4},
			want: 2,
		},
		{
			name: "Single element [0]",
			nums: []int{0},
			want: 0,
		},
		{
			name: "Two elements [1, 2]",
			nums: []int{1, 2},
			want: 1,
		},
		{
			name: "Step by step [1, 1, 1, 1]",
			nums: []int{1, 1, 1, 1},
			want: 3,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := jump(tt.nums)
			if got != tt.want {
				t.Errorf("jump(%v) = %d; want %d", tt.nums, got, tt.want)
			}
		})
	}
}
