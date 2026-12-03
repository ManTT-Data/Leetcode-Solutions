package binarysearch

import "testing"

func TestSearchMatrix(t *testing.T) {
	tests := []struct {
		name   string
		matrix [][]int
		target int
		want   bool
	}{
		{
			name: "Example 1: target found",
			matrix: [][]int{
				{1, 3, 5, 7},
				{10, 11, 16, 20},
				{23, 30, 34, 60},
			},
			target: 3,
			want:   true,
		},
		{
			name: "Example 2: target not found",
			matrix: [][]int{
				{1, 3, 5, 7},
				{10, 11, 16, 20},
				{23, 30, 34, 60},
			},
			target: 13,
			want:   false,
		},
		{
			name:   "Single element found",
			matrix: [][]int{{5}},
			target: 5,
			want:   true,
		},
		{
			name:   "Single row not found",
			matrix: [][]int{{1, 3, 5}},
			target: 4,
			want:   false,
		},
		{
			name:   "Last element in matrix",
			matrix: [][]int{{1, 2}, {3, 4}},
			target: 4,
			want:   true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := searchMatrix(tt.matrix, tt.target)
			if got != tt.want {
				t.Errorf("searchMatrix(%v, %d) = %v; want %v", tt.matrix, tt.target, got, tt.want)
			}
		})
	}
}
