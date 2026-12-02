package string_problems

// Problem: 5. Longest Palindromic Substring
// Difficulty: Medium
// Link: https://leetcode.com/problems/longest-palindromic-substring/
//
// Time Complexity: O(n^2) - Với mỗi tâm trong `n` vị trí, mở rộng tối đa `O(n)` bước.
// Space Complexity: O(1) - Chỉ dùng biến lưu vị trí bắt đầu và độ dài lớn nhất.

// longestPalindrome tìm chuỗi con đối xứng (palindrome) dài nhất trong `s`.
//
// Ý tưởng giải thuật (Expand Around Center):
// - Một chuỗi đối xứng luôn đối xứng qua tâm của nó:
//   + Độ dài lẻ: tâm là 1 ký tự `(i, i)`.
//   + Độ dài chẵn: tâm là khoảng giữa 2 ký tự `(i, i + 1)`.
// - Tại mỗi chỉ số `i`, mở rộng ra hai phía từ cả 2 loại tâm để tìm độ dài đối xứng lớn nhất
//   và cập nhật `start`, `maxLen`.
func longestPalindrome(s string) string {
	if len(s) < 2 {
		return s
	}

	start, maxLen := 0, 1

	expand := func(left, right int) {
		for left >= 0 && right < len(s) && s[left] == s[right] {
			if currLen := right - left + 1; currLen > maxLen {
				start = left
				maxLen = currLen
			}
			left--
			right++
		}
	}

	for i := 0; i < len(s); i++ {
		expand(i, i)
		expand(i, i+1)
	}

	return s[start : start+maxLen]
}
