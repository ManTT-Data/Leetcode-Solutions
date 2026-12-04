package twopointer

import (
	"reflect"
	"testing"
)

func TestTwoSumII(t *testing.T) {
	tests := []struct {
		name    string
		numbers []int
		target  int
		want    []int
	}{
		{
			name:    "Example 1: [2, 7, 11, 15], target 9",
			numbers: []int{2, 7, 11, 15},
			target:  9,
			want:    []int{1, 2},
		},
		{
			name:    "Example 2: [2, 3, 4], target 6",
			numbers: []int{2, 3, 4},
			target:  6,
			want:    []int{1, 3},
		},
		{
			name:    "Example 3: [-1, 0], target -1",
			numbers: []int{-1, 0},
			target:  -1,
			want:    []int{1, 2},
		},
		{
			name:    "Duplicate elements forming target",
			numbers: []int{1, 3, 3, 5},
			target:  6,
			want:    []int{1, 4},
		},
		{
			name:    "Adjacent duplicates in middle",
			numbers: []int{1, 3, 3, 6},
			target:  6,
			want:    []int{2, 3},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := twoSum(tt.numbers, tt.target)
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("twoSum(%v, %d) = %v; want %v", tt.numbers, tt.target, got, tt.want)
			}
		})
	}
}
