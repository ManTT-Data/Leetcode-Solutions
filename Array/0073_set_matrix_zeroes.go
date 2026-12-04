package array

// Problem: 73. Set Matrix Zeroes
// Difficulty: Medium
// Link: https://leetcode.com/problems/set-matrix-zeroes/
//
// Time Complexity: O(m * n) - Duyệt qua ma trận một số hằng số lần.
// Space Complexity: O(1) - Tận dụng chính hàng đầu tiên và cột đầu tiên làm mảng đánh dấu.

// setZeroes đặt toàn bộ hàng và cột của những phần tử mang giá trị 0 về 0 tại chỗ.
//
// Ý tưởng giải thuật (In-place Markers):
// 1. Dùng 2 biến cờ `firstRowZero` và `firstColZero` để ghi nhận hàng 0 hoặc cột 0 ban đầu có chứa số 0 không.
// 2. Duyệt các ô `(i, j)` với `i >= 1, j >= 1`: nếu `matrix[i][j] == 0`, đánh dấu `matrix[i][0] = 0` và `matrix[0][j] = 0`.
// 3. Duyệt lại các ô `(i, j)` với `i >= 1, j >= 1`: nếu `matrix[i][0] == 0` hoặc `matrix[0][j] == 0`, gán `matrix[i][j] = 0`.
// 4. Cuối cùng xử lý riêng hàng 0 và cột 0 dựa trên `firstRowZero` và `firstColZero`.
func setZeroes(matrix [][]int) {
	m, n := len(matrix), len(matrix[0])
	firstRowZero := false
	firstColZero := false

	for j := 0; j < n; j++ {
		if matrix[0][j] == 0 {
			firstRowZero = true
			break
		}
	}

	for i := 0; i < m; i++ {
		if matrix[i][0] == 0 {
			firstColZero = true
			break
		}
	}

	for i := 1; i < m; i++ {
		for j := 1; j < n; j++ {
			if matrix[i][j] == 0 {
				matrix[i][0] = 0
				matrix[0][j] = 0
			}
		}
	}

	for i := 1; i < m; i++ {
		for j := 1; j < n; j++ {
			if matrix[i][0] == 0 || matrix[0][j] == 0 {
				matrix[i][j] = 0
			}
		}
	}

	if firstRowZero {
		for j := 0; j < n; j++ {
			matrix[0][j] = 0
		}
	}

	if firstColZero {
		for i := 0; i < m; i++ {
			matrix[i][0] = 0
		}
	}
}
