package tree

// Problem: 114. Flatten Binary Tree to Linked List
// Difficulty: Medium
// Link: https://leetcode.com/problems/flatten-binary-tree-to-linked-list/
//
// Time Complexity: O(n) - Mỗi cạnh trong cây được đi qua tối đa một số hằng số lần.
// Space Complexity: O(1) - Làm phẳng trực tiếp tại chỗ (in-place) theo kỹ thuật Morris, không dùng ngăn xếp đệ quy.

// flatten chuyển đổi cây nhị phân tại chỗ thành một danh sách liên kết đơn (dùng con trỏ `Right`,
// con trỏ `Left` luôn bằng `nil`) theo đúng thứ tự duyệt Pre-order.
//
// Ý tưởng giải thuật (Morris-like In-place Flattening):
// - Duyệt con trỏ `curr` bắt đầu từ `root`:
//   + Nếu `curr.Left != nil`:
//     1. Tìm nút phải nhất `pred` của cây con bên trái (`curr.Left`), vì trong Pre-order,
//        toàn bộ cây con phải `curr.Right` sẽ được thăm ngay sau `pred`.
//     2. Nối `pred.Right = curr.Right`.
//     3. Đưa nhánh trái sang bên phải: `curr.Right = curr.Left`, và xóa nhánh trái `curr.Left = nil`.
//   + Tiến sang nút kế tiếp `curr = curr.Right`.
func flatten(root *TreeNode) {
	curr := root
	for curr != nil {
		if curr.Left != nil {
			pred := curr.Left
			for pred.Right != nil {
				pred = pred.Right
			}
			pred.Right = curr.Right
			curr.Right = curr.Left
			curr.Left = nil
		}
		curr = curr.Right
	}
}
