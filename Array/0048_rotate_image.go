package array

// Problem: 48. Rotate Image
// Difficulty: Medium
// Link: https://leetcode.com/problems/rotate-image/
//
// Time Complexity: O(n^2) - Duyệt qua nửa trên đường chéo chính để chuyển vị, rồi đảo ngược từng hàng.
// Space Complexity: O(1) - Xoay ma trận tại chỗ (in-place).

// rotate xoay ma trận vuông `n x n` một góc 90 độ theo chiều kim đồng hồ tại chỗ.
//
// Ý tưởng giải thuật (Transpose + Reverse Rows):
// 1. Chuyển vị ma trận (Transpose): Hoán đổi `matrix[i][j]` với `matrix[j][i]` cho mọi `j > i`.
// 2. Đảo ngược từng hàng (Reverse): Hoán đổi phần tử đối xứng theo chiều ngang trong mỗi hàng.
//    Kết hợp hai phép biến đổi này cho đúng phép xoay 90 độ theo chiều kim đồng hồ.
func rotate(matrix [][]int) {
	n := len(matrix)

	for i := 0; i < n; i++ {
		for j := i + 1; j < n; j++ {
			matrix[i][j], matrix[j][i] = matrix[j][i], matrix[i][j]
		}
	}

	for i := 0; i < n; i++ {
		for left, right := 0, n-1; left < right; left, right = left+1, right-1 {
			matrix[i][left], matrix[i][right] = matrix[i][right], matrix[i][left]
		}
	}
}
