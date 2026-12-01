package tree

// Problem: 199. Binary Tree Right Side View
// Difficulty: Medium
// Link: https://leetcode.com/problems/binary-tree-right-side-view/
//
// Time Complexity: O(n) - Mỗi nút được đưa vào hàng đợi và xử lý đúng 1 lần.
// Space Complexity: O(n) - Hàng đợi BFS chứa tối đa số nút ở tầng rộng nhất.

// rightSideView trả về danh sách giá trị các nút nhìn thấy được khi đứng từ bên phải cây nhị phân
// (theo thứ tự từ trên xuống dưới).
//
// Ý tưởng giải thuật (BFS Level Order):
// - Duyệt cây theo từng tầng từ trái sang phải bằng hàng đợi.
// - Ở mỗi tầng có `levelSize` nút, nút cuối cùng (`i == levelSize - 1`) chính là nút ngoài cùng bên phải
//   mà ta nhìn thấy ở tầng đó.
func rightSideView(root *TreeNode) []int {
	if root == nil {
		return []int{}
	}

	var res []int
	queue := []*TreeNode{root}

	for len(queue) > 0 {
		levelSize := len(queue)

		for i := 0; i < levelSize; i++ {
			node := queue[0]
			queue = queue[1:]

			if i == levelSize-1 {
				res = append(res, node.Val)
			}
			if node.Left != nil {
				queue = append(queue, node.Left)
			}
			if node.Right != nil {
				queue = append(queue, node.Right)
			}
		}
	}

	return res
}
