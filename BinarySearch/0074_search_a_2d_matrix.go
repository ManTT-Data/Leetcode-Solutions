package binarysearch

// Problem: 74. Search a 2D Matrix
// Difficulty: Medium
// Link: https://leetcode.com/problems/search-a-2d-matrix/
//
// Time Complexity: O(log(m * n)) - Tìm kiếm nhị phân trên mảng ảo có kích thước `m * n`.
// Space Complexity: O(1) - Chỉ sử dụng các biến chỉ số hằng số.

// searchMatrix tìm kiếm `target` trong ma trận `m x n` có tính chất:
// mỗi hàng được sắp xếp tăng dần và phần tử đầu hàng sau lớn hơn phần tử cuối hàng trước.
//
// Ý tưởng giải thuật (Binary Search trên ma trận trải phẳng ảo):
// - Coi ma trận `m x n` như một mảng 1 chiều tăng dần có `m * n` phần tử.
// - Với chỉ số `mid` trong `[0, m*n - 1]`, tọa độ tương ứng trong ma trận là:
//   `row = mid / n`, `col = mid % n`.
// - Thực hiện tìm kiếm nhị phân chuẩn trên `[0, m*n - 1]`.
func searchMatrix(matrix [][]int, target int) bool {
	if len(matrix) == 0 || len(matrix[0]) == 0 {
		return false
	}

	m, n := len(matrix), len(matrix[0])
	left, right := 0, m*n-1

	for left <= right {
		mid := left + (right-left)/2
		val := matrix[mid/n][mid%n]
		if val == target {
			return true
		}
		if val < target {
			left = mid + 1
		} else {
			right = mid - 1
		}
	}

	return false
}
