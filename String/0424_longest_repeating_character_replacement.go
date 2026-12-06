package string_problems

// Problem: 424. Longest Repeating Character Replacement
// Difficulty: Medium
// Link: https://leetcode.com/problems/longest-repeating-character-replacement/
//
// Time Complexity: O(n) - Con trỏ phải và con trỏ trái mỗi con trỏ chỉ dịch chuyển tối đa `n` lần.
// Space Complexity: O(1) - Dùng mảng đếm cố định 26 ký tự chữ cái in hoa.

// characterReplacement tìm độ dài chuỗi con dài nhất chứa toàn ký tự giống nhau
// sau khi được phép thay thế tối đa `k` ký tự bất kỳ trong chuỗi `s`.
//
// Ý tưởng giải thuật (Sliding Window):
// - Với cửa sổ `[left, right]`, gọi `maxFreq` là tần suất xuất hiện nhiều nhất của một ký tự trong cửa sổ.
// - Số phép thay thế tối thiểu để biến toàn bộ cửa sổ thành cùng một ký tự là `(right - left + 1) - maxFreq`.
// - Nếu giá trị này `> k`, cửa sổ không hợp lệ -> giảm tần suất `s[left]` và dịch `left++`.
// - Kích thước lớn nhất của cửa sổ hợp lệ chính là kết quả cần tìm.
func characterReplacement(s string, k int) int {
	var count [26]int
	left := 0
	maxFreq := 0
	maxLen := 0

	for right := 0; right < len(s); right++ {
		idx := s[right] - 'A'
		count[idx]++
		if count[idx] > maxFreq {
			maxFreq = count[idx]
		}

		if (right-left+1)-maxFreq > k {
			count[s[left]-'A']--
			left++
		}

		if currLen := right - left + 1; currLen > maxLen {
			maxLen = currLen
		}
	}

	return maxLen
}
