package string_problems

// Problem: 49. Group Anagrams
// Difficulty: Medium
// Link: https://leetcode.com/problems/group-anagrams/
//
// Time Complexity: O(n * k) - Với `n` là số lượng chuỗi và `k` là độ dài tối đa của một chuỗi.
// Space Complexity: O(n * k) - Lưu trữ toàn bộ các chuỗi theo nhóm trong hash map.

// groupAnagrams gom nhóm các chuỗi là đảo chữ (anagram) của nhau.
//
// Ý tưởng giải thuật (Character Frequency Key):
// - Hai chuỗi là anagram khi và chỉ khi chúng có cùng tần suất xuất hiện của 26 chữ cái `'a'..'z'`.
// - Trong Go, mảng cố định `[26]int` là kiểu so sánh được (comparable), nên có thể dùng trực tiếp
//   làm khóa cho `map[[26]int][]string` mà không cần sắp xếp từng chuỗi (tốn O(k log k)).
func groupAnagrams(strs []string) [][]string {
	groups := make(map[[26]int][]string)

	for _, s := range strs {
		var count [26]int
		for i := 0; i < len(s); i++ {
			count[s[i]-'a']++
		}
		groups[count] = append(groups[count], s)
	}

	res := make([][]string, 0, len(groups))
	for _, group := range groups {
		res = append(res, group)
	}
	return res
}
