package tree

import (
	"math"
	"testing"
)

func TestIsValidBST(t *testing.T) {
	tests := []struct {
		name  string
		input []*int
		want  bool
	}{
		{
			name:  "Example 1: valid BST [2, 1, 3]",
			input: []*int{intPtr(2), intPtr(1), intPtr(3)},
			want:  true,
		},
		{
			name:  "Example 2: invalid BST [5, 1, 4, null, null, 3, 6]",
			input: []*int{intPtr(5), intPtr(1), intPtr(4), nil, nil, intPtr(3), intPtr(6)},
			want:  false,
		},
		{
			name:  "Right subtree violates ancestor bound [5, 4, 6, null, null, 3, 7]",
			input: []*int{intPtr(5), intPtr(4), intPtr(6), nil, nil, intPtr(3), intPtr(7)},
			want:  false,
		},
		{
			name:  "Duplicate values are invalid [2, 2, 2]",
			input: []*int{intPtr(2), intPtr(2), intPtr(2)},
			want:  false,
		},
		{
			name:  "Single node with MaxInt32",
			input: []*int{intPtr(math.MaxInt32)},
			want:  true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			root := buildTreeFromLevelOrder(tt.input)
			got := isValidBST(root)
			if got != tt.want {
				t.Errorf("isValidBST(%v) = %v; want %v", tt.input, got, tt.want)
			}
		})
	}
}
