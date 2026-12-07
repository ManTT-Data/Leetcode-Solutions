package tree

import (
	"reflect"
	"testing"
)

// extractRightChain trích xuất danh sách giá trị dọc theo chuỗi `Right` và kiểm tra mọi con trỏ `Left` đều bằng nil.
func extractRightChain(t *testing.T, root *TreeNode) []int {
	t.Helper()
	res := []int{}
	for curr := root; curr != nil; curr = curr.Right {
		if curr.Left != nil {
			t.Fatalf("node with Val=%d still has non-nil Left child (Val=%d)", curr.Val, curr.Left.Val)
		}
		res = append(res, curr.Val)
	}
	return res
}

func TestFlatten(t *testing.T) {
	tests := []struct {
		name  string
		input []*int
		want  []int
	}{
		{
			name:  "Example 1: [1, 2, 5, 3, 4, null, 6]",
			input: []*int{intPtr(1), intPtr(2), intPtr(5), intPtr(3), intPtr(4), nil, intPtr(6)},
			want:  []int{1, 2, 3, 4, 5, 6},
		},
		{
			name:  "Example 2: empty tree []",
			input: []*int{},
			want:  []int{},
		},
		{
			name:  "Example 3: single node [0]",
			input: []*int{intPtr(0)},
			want:  []int{0},
		},
		{
			name:  "Left-skewed tree [1, 2, null, 3]",
			input: []*int{intPtr(1), intPtr(2), nil, intPtr(3)},
			want:  []int{1, 2, 3},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			root := buildTreeFromLevelOrder(tt.input)
			flatten(root)
			got := extractRightChain(t, root)
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("flatten(%v) chain = %v; want %v", tt.input, got, tt.want)
			}
		})
	}
}
