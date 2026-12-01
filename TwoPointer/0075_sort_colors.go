package twopointer

// Problem: 75. Sort Colors
// Difficulty: Medium
// Link: https://leetcode.com/problems/sort-colors/
//
// Time Complexity: O(n) - Duyệt mảng một lần duy nhất (One-pass).
// Space Complexity: O(1) - Sắp xếp tại chỗ (in-place) chỉ dùng 3 con trỏ.

// sortColors sắp xếp tại chỗ mảng chỉ chứa các giá trị 0, 1, 2 theo thứ tự tăng dần.
//
// Ý tưởng giải thuật (Dutch National Flag - 3-way Partitioning):
// Duy trì 3 con trỏ `low`, `mid`, `high`:
// - `[0 .. low-1]`: toàn bộ là số 0.
// - `[low .. mid-1]`: toàn bộ là số 1.
// - `[mid .. high]`: vùng chưa xét.
// - `[high+1 .. n-1]`: toàn bộ là số 2.
//
// Khi `mid <= high`:
// - Nếu `nums[mid] == 0`: hoán đổi `nums[low]` và `nums[mid]`, tăng cả `low` và `mid`.
// - Nếu `nums[mid] == 1`: giữ nguyên, chỉ tăng `mid`.
// - Nếu `nums[mid] == 2`: hoán đổi `nums[mid]` và `nums[high]`, giảm `high` (không tăng `mid` vì phần tử mới hoán đổi từ `high` về chưa được kiểm tra).
func sortColors(nums []int) {
	low, mid, high := 0, 0, len(nums)-1

	for mid <= high {
		switch nums[mid] {
		case 0:
			nums[low], nums[mid] = nums[mid], nums[low]
			low++
			mid++
		case 1:
			mid++
		case 2:
			nums[mid], nums[high] = nums[high], nums[mid]
			high--
		}
	}
}
