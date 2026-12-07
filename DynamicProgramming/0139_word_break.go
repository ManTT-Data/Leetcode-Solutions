package dynamicprogramming

// Problem: 139. Word Break
// Difficulty: Medium
// Link: https://leetcode.com/problems/word-break/
//
// Time Complexity: O(n * L^2) - Với `n = len(s)` và `L` là độ dài từ dài nhất trong `wordDict` (cắt chuỗi và băm chuỗi con mất O(L)).
// Space Complexity: O(n + W) - Mảng DP kích thước `n + 1` và hash set chứa các từ trong `wordDict`.

// wordBreak kiểm tra xem chuỗi `s` có thể được tách thành một dãy các từ nằm trong `wordDict` hay không
// (mỗi từ trong từ điển có thể được sử dụng nhiều lần).
//
// Ý tưởng giải thuật (Bottom-Up Dynamic Programming):
// 1. Đưa các từ trong `wordDict` vào `wordSet` để tra cứu nhanh, đồng thời ghi nhận `maxLen` là độ dài từ dài nhất.
// 2. Định nghĩa `dp[i] = true` nếu tiền tố `s[:i]` có thể phân tách hợp lệ (`dp[0] = true`).
// 3. Với mỗi `i` từ `1` đến `len(s)`, chỉ cần xét các điểm cắt `j` sao cho `i - j <= maxLen`:
//    - Nếu `dp[j] == true` và `s[j:i]` thuộc `wordSet` thì `dp[i] = true` và dừng vòng lặp trong.
func wordBreak(s string, wordDict []string) bool {
	wordSet := make(map[string]struct{}, len(wordDict))
	maxLen := 0
	for _, w := range wordDict {
		wordSet[w] = struct{}{}
		if len(w) > maxLen {
			maxLen = len(w)
		}
	}

	n := len(s)
	dp := make([]bool, n+1)
	dp[0] = true

	for i := 1; i <= n; i++ {
		start := 0
		if i-maxLen > start {
			start = i - maxLen
		}
		for j := i - 1; j >= start; j-- {
			if dp[j] {
				if _, ok := wordSet[s[j:i]]; ok {
					dp[i] = true
					break
				}
			}
		}
	}

	return dp[n]
}
