package tree

// Problem: 98. Validate Binary Search Tree
// Difficulty: Medium
// Link: https://leetcode.com/problems/validate-binary-search-tree/
//
// Time Complexity: O(n) - Mỗi nút trong cây được thăm tối đa 1 lần.
// Space Complexity: O(h) - Bộ nhớ ngăn xếp đệ quy tỷ lệ với chiều cao cây `h` (worst case O(n), cây cân bằng O(log n)).

// isValidBST kiểm tra xem cây nhị phân có phải là cây nhị phân tìm kiếm (BST) hợp lệ hay không.
//
// Ý tưởng giải thuật (DFS với cận trên/cận dưới):
// - Mọi nút trong cây con trái phải có giá trị nhỏ hơn hẳn giá trị nút cha (và các tổ tiên phía trên).
// - Mọi nút trong cây con phải phải có giá trị lớn hơn hẳn giá trị nút cha.
// - Dùng con trỏ `*int` (`low`, `high`) để biểu diễn khoảng mở `(low, high)` hợp lệ cho từng nút,
//   tránh vấn đề tràn số khi giá trị nút chạm biên `math.MinInt32` hoặc `math.MaxInt32`.
func isValidBST(root *TreeNode) bool {
	return validateBST(root, nil, nil)
}

func validateBST(node *TreeNode, low, high *int) bool {
	if node == nil {
		return true
	}
	if low != nil && node.Val <= *low {
		return false
	}
	if high != nil && node.Val >= *high {
		return false
	}

	return validateBST(node.Left, low, &node.Val) && validateBST(node.Right, &node.Val, high)
}
