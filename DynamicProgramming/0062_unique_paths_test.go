package dynamicprogramming

import "testing"

func TestUniquePaths(t *testing.T) {
	tests := []struct {
		name string
		m    int
		n    int
		want int
	}{
		{
			name: "Example 1: m = 3, n = 7",
			m:    3,
			n:    7,
			want: 28,
		},
		{
			name: "Example 2: m = 3, n = 2",
			m:    3,
			n:    2,
			want: 3,
		},
		{
			name: "1x1 grid",
			m:    1,
			n:    1,
			want: 1,
		},
		{
			name: "Single row 1x10",
			m:    1,
			n:    10,
			want: 1,
		},
		{
			name: "Symmetric 7x3 grid",
			m:    7,
			n:    3,
			want: 28,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := uniquePaths(tt.m, tt.n)
			if got != tt.want {
				t.Errorf("uniquePaths(%d, %d) = %d; want %d", tt.m, tt.n, got, tt.want)
			}
		})
	}
}
