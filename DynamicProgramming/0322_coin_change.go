package dynamicprogramming

// Problem: 322. Coin Change
// Difficulty: Medium
// Link: https://leetcode.com/problems/coin-change/
//
// Time Complexity: O(amount * len(coins)) - Tính lần lượt từ 1 đến `amount`, mỗi bước duyệt qua các mệnh giá xu.
// Space Complexity: O(amount) - Mảng DP 1 chiều kích thước `amount + 1`.

// coinChange tìm số lượng đồng xu ít nhất cần dùng để tạo thành tổng `amount`.
// Trả về -1 nếu không thể tạo thành tổng đó.
//
// Ý tưởng giải thuật (Bottom-Up Dynamic Programming):
// 1. Khởi tạo mảng `dp` kích thước `amount + 1`:
//    - `dp[0] = 0` (cần 0 xu để tạo tổng 0).
//    - Các phần tử còn lại gán giá trị vô cực giả định `inf = amount + 1` (vì số xu tối đa không thể vượt quá `amount`).
// 2. Với mỗi số tiền `x` từ 1 đến `amount`:
//    - Duyệt từng mệnh giá `coin` trong `coins`:
//      + Nếu `coin <= x` và `dp[x-coin] + 1 < dp[x]`, cập nhật `dp[x] = dp[x-coin] + 1`.
// 3. Nếu `dp[amount] > amount`, trả về -1; ngược lại trả về `dp[amount]`.
func coinChange(coins []int, amount int) int {
	inf := amount + 1
	dp := make([]int, amount+1)
	for i := 1; i <= amount; i++ {
		dp[i] = inf
	}

	for x := 1; x <= amount; x++ {
		for _, coin := range coins {
			if coin <= x && dp[x-coin]+1 < dp[x] {
				dp[x] = dp[x-coin] + 1
			}
		}
	}

	if dp[amount] > amount {
		return -1
	}
	return dp[amount]
}
