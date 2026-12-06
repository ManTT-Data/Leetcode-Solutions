package greedy

import "testing"

func TestEraseOverlapIntervals(t *testing.T) {
	tests := []struct {
		name      string
		intervals [][]int
		want      int
	}{
		{
			name:      "Example 1: [[1, 2], [2, 3], [3, 4], [1, 3]]",
			intervals: [][]int{{1, 2}, {2, 3}, {3, 4}, {1, 3}},
			want:      1,
		},
		{
			name:      "Example 2: identical intervals",
			intervals: [][]int{{1, 2}, {1, 2}, {1, 2}},
			want:      2,
		},
		{
			name:      "Example 3: already non-overlapping",
			intervals: [][]int{{1, 2}, {2, 3}},
			want:      0,
		},
		{
			name:      "Long interval covering multiple short intervals",
			intervals: [][]int{{1, 100}, {11, 22}, {1, 11}, {2, 12}},
			want:      2,
		},
		{
			name:      "Negative coordinates",
			intervals: [][]int{{-52, 31}, {-73, -26}, {82, 97}, {-65, -11}, {-62, -49}},
			want:      3,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cp := make([][]int, len(tt.intervals))
			for i := range tt.intervals {
				cp[i] = []int{tt.intervals[i][0], tt.intervals[i][1]}
			}
			got := eraseOverlapIntervals(cp)
			if got != tt.want {
				t.Errorf("eraseOverlapIntervals(%v) = %d; want %d", tt.intervals, got, tt.want)
			}
		})
	}
}
