package binarysearch

import "testing"

func TestMinEatingSpeed(t *testing.T) {
	tests := []struct {
		name  string
		piles []int
		h     int
		want  int
	}{
		{
			name:  "Example 1: [3, 6, 7, 11], h = 8",
			piles: []int{3, 6, 7, 11},
			h:     8,
			want:  4,
		},
		{
			name:  "Example 2: [30, 11, 23, 4, 20], h = 5",
			piles: []int{30, 11, 23, 4, 20},
			h:     5,
			want:  30,
		},
		{
			name:  "Example 3: [30, 11, 23, 4, 20], h = 6",
			piles: []int{30, 11, 23, 4, 20},
			h:     6,
			want:  23,
		},
		{
			name:  "Large single pile requiring speed 1",
			piles: []int{1000000000},
			h:     1000000000,
			want:  1,
		},
		{
			name:  "Large values overflow check",
			piles: []int{805306368, 805306368, 805306368},
			h:     1000000000,
			want:  3,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := minEatingSpeed(tt.piles, tt.h)
			if got != tt.want {
				t.Errorf("minEatingSpeed(%v, %d) = %d; want %d", tt.piles, tt.h, got, tt.want)
			}
		})
	}
}
