package string_problems

// Problem: 567. Permutation in String
// Difficulty: Medium
// Link: https://leetcode.com/problems/permutation-in-string/
//
// Time Complexity: O(len(s1) + len(s2)) - Duyệt cửa sổ cố định độ dài `len(s1)` trên `s2`, so sánh mảng 26 phần tử trong O(1).
// Space Complexity: O(1) - Hai mảng đếm tần suất cố định 26 phần tử.

// checkInclusion kiểm tra xem chuỗi `s2` có chứa một chuỗi con liên tiếp là hoán vị của `s1` hay không.
//
// Ý tưởng giải thuật (Fixed-Size Sliding Window):
// 1. Nếu `len(s1) > len(s2)`, chắc chắn trả về `false`.
// 2. Đếm tần suất 26 chữ cái thường của `s1` vào `need` và của `len(s1)` ký tự đầu tiên trong `s2` vào `window`.
// 3. Nếu `need == window`, trả về `true`.
// 4. Trượt cửa sổ sang phải từng bước: thêm ký tự mới `s2[i]`, bớt ký tự cũ `s2[i - len(s1)]`,
//    và kiểm tra `need == window`.
func checkInclusion(s1 string, s2 string) bool {
	m, n := len(s1), len(s2)
	if m > n {
		return false
	}

	var need, window [26]int
	for i := 0; i < m; i++ {
		need[s1[i]-'a']++
		window[s2[i]-'a']++
	}

	if need == window {
		return true
	}

	for i := m; i < n; i++ {
		window[s2[i]-'a']++
		window[s2[i-m]-'a']--
		if need == window {
			return true
		}
	}

	return false
}
