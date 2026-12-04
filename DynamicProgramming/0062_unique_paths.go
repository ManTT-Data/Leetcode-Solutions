package dynamicprogramming

// Problem: 62. Unique Paths
// Difficulty: Medium
// Link: https://leetcode.com/problems/unique-paths/
//
// Time Complexity: O(m * n) - Duyệt qua các ô của lưới kích thước `m x n`.
// Space Complexity: O(min(m, n)) - Tối ưu hóa mảng quy hoạch động 1 chiều theo chiều nhỏ hơn.

// uniquePaths đếm số đường đi phân biệt từ góc trên bên trái `(0, 0)` đến góc dưới bên phải `(m-1, n-1)`
// khi mỗi bước chỉ được đi sang phải hoặc đi xuống dưới.
//
// Ý tưởng giải thuật (Dynamic Programming tối ưu không gian):
// - Số cách đi đến ô `(i, j)` bằng tổng số cách đi từ ô bên trên `(i-1, j)` và ô bên trái `(i, j-1)`.
// - Hoán đổi `m, n` nếu `n > m` để mảng 1 chiều `dp` chỉ tốn `O(min(m, n))` bộ nhớ.
// - Khởi tạo hàng đầu tiên toàn bộ là 1 (`dp[j] = 1`), sau đó lặp `m - 1` hàng tiếp theo với `dp[j] += dp[j-1]`.
func uniquePaths(m int, n int) int {
	if n > m {
		m, n = n, m
	}

	dp := make([]int, n)
	for j := range dp {
		dp[j] = 1
	}

	for i := 1; i < m; i++ {
		for j := 1; j < n; j++ {
			dp[j] += dp[j-1]
		}
	}

	return dp[n-1]
}
