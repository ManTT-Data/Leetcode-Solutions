package tree

// Problem: 105. Construct Binary Tree from Preorder and Inorder Traversal
// Difficulty: Medium
// Link: https://leetcode.com/problems/construct-binary-tree-from-preorder-and-inorder-traversal/
//
// Time Complexity: O(n) - Xây dựng map vị trí `inorder` mất O(n) và mỗi nút được tạo đúng 1 lần.
// Space Complexity: O(n) - Hash map lưu `n` phần tử `inorder` và ngăn xếp đệ quy tối đa O(n).

// buildTree dựng lại cây nhị phân từ hai mảng duyệt `preorder` (Gốc -> Trái -> Phải)
// và `inorder` (Trái -> Gốc -> Phải), với giả định các giá trị trong cây là phân biệt.
//
// Ý tưởng giải thuật (Divide and Conquer + Hash Map):
// 1. Lưu ánh xạ `giá trị -> chỉ số` của mảng `inorder` vào `inIdxMap` để tìm vị trí nút gốc trong O(1).
// 2. Duy trì con trỏ `preIdx` duyệt tuần tự từ đầu mảng `preorder`:
//    - Phần tử `preorder[preIdx]` luôn là nút gốc của cây con hiện tại.
//    - Vị trí `mid = inIdxMap[rootVal]` chia đoạn `[inLeft, inRight]` của `inorder` thành:
//      + Cây con trái: `[inLeft, mid - 1]`
//      + Cây con phải: `[mid + 1, inRight]`
// 3. Xây dựng cây con trái trước rồi đến cây con phải (khớp thứ tự duyệt `preorder`).
func buildTree(preorder []int, inorder []int) *TreeNode {
	inIdxMap := make(map[int]int, len(inorder))
	for i, val := range inorder {
		inIdxMap[val] = i
	}

	preIdx := 0
	var build func(inLeft, inRight int) *TreeNode
	build = func(inLeft, inRight int) *TreeNode {
		if inLeft > inRight {
			return nil
		}

		rootVal := preorder[preIdx]
		preIdx++

		root := &TreeNode{Val: rootVal}
		mid := inIdxMap[rootVal]

		root.Left = build(inLeft, mid-1)
		root.Right = build(mid+1, inRight)
		return root
	}

	return build(0, len(inorder)-1)
}
