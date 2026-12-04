package twopointer

// Problem: 167. Two Sum II - Input Array Is Sorted
// Difficulty: Medium
// Link: https://leetcode.com/problems/two-sum-ii-input-array-is-sorted/
//
// Time Complexity: O(n) - Hai con trỏ tiến dần về phía nhau, duyệt tối đa `n` phần tử.
// Space Complexity: O(1) - Chỉ sử dụng bộ nhớ phụ hằng số.

// twoSum tìm hai phần tử trong mảng không giảm `numbers` có tổng bằng `target`
// và trả về chỉ số 1-indexed `[index1, index2]` (`1 <= index1 < index2 <= len(numbers)`).
//
// Ý tưởng giải thuật (Two Pointers):
// - Đặt `left = 0` (đầu mảng) và `right = len(numbers) - 1` (cuối mảng).
// - Tính `sum = numbers[left] + numbers[right]`:
//   + Nếu `sum == target`: trả về `[]int{left + 1, right + 1}`.
//   + Nếu `sum < target`: cần tổng lớn hơn, tăng `left++`.
//   + Nếu `sum > target`: cần tổng nhỏ hơn, giảm `right--`.
func twoSum(numbers []int, target int) []int {
	left, right := 0, len(numbers)-1

	for left < right {
		sum := numbers[left] + numbers[right]
		if sum == target {
			return []int{left + 1, right + 1}
		}
		if sum < target {
			left++
		} else {
			right--
		}
	}

	return []int{-1, -1}
}
