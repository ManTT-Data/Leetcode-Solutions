package dynamicprogramming

import "sort"

// Problem: 300. Longest Increasing Subsequence
// Difficulty: Medium
// Link: https://leetcode.com/problems/longest-increasing-subsequence/
//
// Time Complexity: O(n log n) - Với mỗi phần tử trong `nums`, tìm kiếm nhị phân trên mảng `tails`.
// Space Complexity: O(n) - Mảng `tails` chứa tối đa `n` phần tử.

// lengthOfLIS tìm độ dài dãy con tăng nghiêm ngặt dài nhất (Longest Increasing Subsequence).
//
// Ý tưởng giải thuật (Patience Sorting + Binary Search):
// - Duy trì mảng `tails` luôn tăng dần, trong đó `tails[i]` là giá trị kết thúc nhỏ nhất có thể
//   của một dãy con tăng có độ dài `i + 1`.
// - Với mỗi phần tử `num` trong `nums`:
//   + Tìm chỉ số `idx` đầu tiên trong `tails` sao cho `tails[idx] >= num` (bằng Binary Search).
//   + Nếu `idx == len(tails)`: `num` lớn hơn tất cả phần tử cuối hiện tại, nối vào cuối `tails`.
//   + Ngược lại: thay `tails[idx] = num` để giữ phần tử kết thúc nhỏ hơn, tạo điều kiện mở rộng dãy tốt hơn về sau.
// - Độ dài của `tails` chính là độ dài LIS cần tìm.
func lengthOfLIS(nums []int) int {
	tails := make([]int, 0, len(nums))

	for _, num := range nums {
		idx := sort.SearchInts(tails, num)
		if idx == len(tails) {
			tails = append(tails, num)
		} else {
			tails[idx] = num
		}
	}

	return len(tails)
}
