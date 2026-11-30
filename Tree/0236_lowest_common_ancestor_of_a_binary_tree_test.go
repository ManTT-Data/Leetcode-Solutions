package tree

import "testing"

// findNodeByVal tìm nút có giá trị `val` trong cây (dùng để lấy con trỏ *TreeNode cho test).
func findNodeByVal(root *TreeNode, val int) *TreeNode {
	if root == nil {
		return nil
	}
	if root.Val == val {
		return root
	}
	if left := findNodeByVal(root.Left, val); left != nil {
		return left
	}
	return findNodeByVal(root.Right, val)
}

func TestLowestCommonAncestor(t *testing.T) {
	tests := []struct {
		name    string
		input   []*int
		pVal    int
		qVal    int
		wantVal int
	}{
		{
			name:    "Example 1: LCA of 5 and 1 is 3",
			input:   []*int{intPtr(3), intPtr(5), intPtr(1), intPtr(6), intPtr(2), intPtr(0), intPtr(8), nil, nil, intPtr(7), intPtr(4)},
			pVal:    5,
			qVal:    1,
			wantVal: 3,
		},
		{
			name:    "Example 2: LCA of 5 and 4 is 5 (ancestor of itself)",
			input:   []*int{intPtr(3), intPtr(5), intPtr(1), intPtr(6), intPtr(2), intPtr(0), intPtr(8), nil, nil, intPtr(7), intPtr(4)},
			pVal:    5,
			qVal:    4,
			wantVal: 5,
		},
		{
			name:    "Example 3: two-node tree [1, 2]",
			input:   []*int{intPtr(1), intPtr(2)},
			pVal:    1,
			qVal:    2,
			wantVal: 1,
		},
		{
			name:    "Deep nodes in same subtree: 7 and 4 -> 2",
			input:   []*int{intPtr(3), intPtr(5), intPtr(1), intPtr(6), intPtr(2), intPtr(0), intPtr(8), nil, nil, intPtr(7), intPtr(4)},
			pVal:    7,
			qVal:    4,
			wantVal: 2,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			root := buildTreeFromLevelOrder(tt.input)
			p := findNodeByVal(root, tt.pVal)
			q := findNodeByVal(root, tt.qVal)
			got := lowestCommonAncestor(root, p, q)
			if got == nil || got.Val != tt.wantVal {
				t.Errorf("lowestCommonAncestor(%d, %d) = %v; want %d", tt.pVal, tt.qVal, got, tt.wantVal)
			}
		})
	}
}
