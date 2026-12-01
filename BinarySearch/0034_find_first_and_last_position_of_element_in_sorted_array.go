package binarysearch

// Problem: 34. Find First and Last Position of Element in Sorted Array
// Difficulty: Medium
// Link: https://leetcode.com/problems/find-first-and-last-position-of-element-in-sorted-array/
//
// Time Complexity: O(log n) - Thực hiện hai lần tìm kiếm nhị phân để tìm biên trái và biên phải.
// Space Complexity: O(1) - Chỉ sử dụng các biến con trỏ hằng số.

// searchRange tìm vị trí xuất hiện đầu tiên và cuối cùng của `target` trong mảng đã sắp xếp `nums`.
// Trả về `[]int{-1, -1}` nếu không tìm thấy.
//
// Ý tưởng giải thuật (Binary Search):
// - Dùng một hàm trợ giúp `findBound(nums, target, isFirst)` để tìm:
//   + Khi `isFirst = true`: nếu `nums[mid] == target`, ghi nhận kết quả và tiếp tục thu hẹp sang trái (`right = mid - 1`).
//   + Khi `isFirst = false`: nếu `nums[mid] == target`, ghi nhận kết quả và tiếp tục thu hẹp sang phải (`left = mid + 1`).
// - Nếu không tìm thấy biên trái (`first == -1`), trả về ngay `[]int{-1, -1}`.
func searchRange(nums []int, target int) []int {
	first := findBound(nums, target, true)
	if first == -1 {
		return []int{-1, -1}
	}
	last := findBound(nums, target, false)
	return []int{first, last}
}

func findBound(nums []int, target int, isFirst bool) int {
	left, right := 0, len(nums)-1
	bound := -1

	for left <= right {
		mid := left + (right-left)/2
		if nums[mid] == target {
			bound = mid
			if isFirst {
				right = mid - 1
			} else {
				left = mid + 1
			}
		} else if nums[mid] < target {
			left = mid + 1
		} else {
			right = mid - 1
		}
	}

	return bound
}
