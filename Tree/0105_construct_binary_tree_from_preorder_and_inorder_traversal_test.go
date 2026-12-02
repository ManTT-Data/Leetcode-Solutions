package tree

import (
	"reflect"
	"testing"
)

// treeToPreOrder chuyển đổi cây nhị phân thành mảng theo thứ tự duyệt Pre-order.
func treeToPreOrder(root *TreeNode) []int {
	var res []int
	var dfs func(node *TreeNode)
	dfs = func(node *TreeNode) {
		if node == nil {
			return
		}
		res = append(res, node.Val)
		dfs(node.Left)
		dfs(node.Right)
	}
	dfs(root)
	return res
}

func TestBuildTree(t *testing.T) {
	tests := []struct {
		name     string
		preorder []int
		inorder  []int
	}{
		{
			name:     "Example 1: [3, 9, 20, 15, 7]",
			preorder: []int{3, 9, 20, 15, 7},
			inorder:  []int{9, 3, 15, 20, 7},
		},
		{
			name:     "Example 2: single node [-1]",
			preorder: []int{-1},
			inorder:  []int{-1},
		},
		{
			name:     "Left-skewed tree",
			preorder: []int{1, 2, 3},
			inorder:  []int{3, 2, 1},
		},
		{
			name:     "Right-skewed tree",
			preorder: []int{1, 2, 3},
			inorder:  []int{1, 2, 3},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			root := buildTree(tt.preorder, tt.inorder)
			gotPre := treeToPreOrder(root)
			gotIn := treeToInOrder(root)
			if !reflect.DeepEqual(gotPre, tt.preorder) || !reflect.DeepEqual(gotIn, tt.inorder) {
				t.Errorf("buildTree(%v, %v) produced pre=%v, in=%v", tt.preorder, tt.inorder, gotPre, gotIn)
			}
		})
	}
}
