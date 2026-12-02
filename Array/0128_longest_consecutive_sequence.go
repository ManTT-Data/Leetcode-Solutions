package array

// Problem: 128. Longest Consecutive Sequence
// Difficulty: Medium
// Link: https://leetcode.com/problems/longest-consecutive-sequence/
//
// Time Complexity: O(n) - Mỗi phần tử chỉ được duyệt qua tối đa 2 lần (một lần đưa vào set, một lần đếm chuỗi).
// Space Complexity: O(n) - Dùng hash set lưu toàn bộ các giá trị phân biệt trong mảng.

// longestConsecutive tìm độ dài dãy số nguyên liên tiếp dài nhất trong mảng chưa sắp xếp.
//
// Ý tưởng giải thuật (Hash Set):
// 1. Đưa toàn bộ phần tử của `nums` vào `numSet` để tra cứu trong O(1).
// 2. Duyệt từng số `num` trong `numSet`:
//    - Chỉ bắt đầu đếm nếu `num - 1` KHÔNG tồn tại trong `numSet` (tức `num` là điểm đầu của một dãy liên tiếp).
//    - Tăng dần `curr` (`num + 1`, `num + 2`, ...) khi còn nằm trong `numSet` và cập nhật `longest`.
func longestConsecutive(nums []int) int {
	if len(nums) == 0 {
		return 0
	}

	numSet := make(map[int]struct{}, len(nums))
	for _, num := range nums {
		numSet[num] = struct{}{}
	}

	longest := 0
	for num := range numSet {
		if _, hasPrev := numSet[num-1]; hasPrev {
			continue
		}

		streak := 1
		curr := num
		for {
			if _, exists := numSet[curr+1]; !exists {
				break
			}
			curr++
			streak++
		}

		if streak > longest {
			longest = streak
		}
	}

	return longest
}
