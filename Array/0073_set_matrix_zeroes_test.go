package array

import (
	"reflect"
	"testing"
)

func TestSetZeroes(t *testing.T) {
	tests := []struct {
		name   string
		matrix [][]int
		want   [][]int
	}{
		{
			name: "Example 1: center zero",
			matrix: [][]int{
				{1, 1, 1},
				{1, 0, 1},
				{1, 1, 1},
			},
			want: [][]int{
				{1, 0, 1},
				{0, 0, 0},
				{1, 0, 1},
			},
		},
		{
			name: "Example 2: zeros on first row corners",
			matrix: [][]int{
				{0, 1, 2, 0},
				{3, 4, 5, 2},
				{1, 3, 1, 5},
			},
			want: [][]int{
				{0, 0, 0, 0},
				{0, 4, 5, 0},
				{0, 3, 1, 0},
			},
		},
		{
			name: "Zero only in first column",
			matrix: [][]int{
				{1, 2, 3},
				{0, 4, 5},
			},
			want: [][]int{
				{0, 2, 3},
				{0, 0, 0},
			},
		},
		{
			name:   "No zeros",
			matrix: [][]int{{1, 2}, {3, 4}},
			want:   [][]int{{1, 2}, {3, 4}},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := make([][]int, len(tt.matrix))
			for i := range tt.matrix {
				got[i] = make([]int, len(tt.matrix[i]))
				copy(got[i], tt.matrix[i])
			}
			setZeroes(got)
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("setZeroes() = %v; want %v", got, tt.want)
			}
		})
	}
}
