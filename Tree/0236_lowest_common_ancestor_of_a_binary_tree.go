package tree

// Problem: 236. Lowest Common Ancestor of a Binary Tree
// Difficulty: Medium
// Link: https://leetcode.com/problems/lowest-common-ancestor-of-a-binary-tree/
//
// Time Complexity: O(n) - Duyệt mỗi nút của cây nhị phân tối đa một lần.
// Space Complexity: O(h) - Bộ nhớ ngăn xếp đệ quy tỷ lệ với chiều cao cây `h` (worst case O(n)).

// lowestCommonAncestor tìm tổ tiên chung gần nhất (LCA) của hai nút `p` và `q` trong cây nhị phân.
//
// Ý tưởng giải thuật (Post-order DFS):
// 1. Trường hợp cơ sở: Nếu `root == nil`, hoặc `root == p`, hoặc `root == q`, trả về `root`.
// 2. Tìm kiếm đệ quy trên cây con trái (`left`) và cây con phải (`right`).
// 3. Nếu cả `left != nil` và `right != nil`: `p` và `q` nằm ở hai nhánh khác nhau,
//    nên `root` chính là tổ tiên chung gần nhất.
// 4. Ngược lại, cả hai nút nằm cùng một phía (hoặc một nút là tổ tiên của nút kia),
//    trả về nhánh khác nil (`left` hoặc `right`).
func lowestCommonAncestor(root, p, q *TreeNode) *TreeNode {
	if root == nil || root == p || root == q {
		return root
	}

	left := lowestCommonAncestor(root.Left, p, q)
	right := lowestCommonAncestor(root.Right, p, q)

	if left != nil && right != nil {
		return root
	}
	if left != nil {
		return left
	}
	return right
}
