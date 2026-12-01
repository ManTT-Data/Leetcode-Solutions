package tree

import (
	"reflect"
	"testing"
)

func TestRightSideView(t *testing.T) {
	tests := []struct {
		name  string
		input []*int
		want  []int
	}{
		{
			name:  "Example 1: [1, 2, 3, null, 5, null, 4]",
			input: []*int{intPtr(1), intPtr(2), intPtr(3), nil, intPtr(5), nil, intPtr(4)},
			want:  []int{1, 3, 4},
		},
		{
			name:  "Example 2: [1, null, 3]",
			input: []*int{intPtr(1), nil, intPtr(3)},
			want:  []int{1, 3},
		},
		{
			name:  "Example 3: empty tree []",
			input: []*int{},
			want:  []int{},
		},
		{
			name:  "Left branch deeper than right branch [1, 2, 3, 4]",
			input: []*int{intPtr(1), intPtr(2), intPtr(3), intPtr(4)},
			want:  []int{1, 3, 4},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			root := buildTreeFromLevelOrder(tt.input)
			got := rightSideView(root)
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("rightSideView(%v) = %v; want %v", tt.input, got, tt.want)
			}
		})
	}
}
