package array

// Problem: 560. Subarray Sum Equals K
// Difficulty: Medium
// Link: https://leetcode.com/problems/subarray-sum-equals-k/
//
// Time Complexity: O(n) - Duyệt mảng một lần kết hợp tra cứu bảng băm trong O(1).
// Space Complexity: O(n) - Hash map lưu tần suất xuất hiện của tối đa `n + 1` tổng tiền tố.

// subarraySum đếm tổng số mảng con liên tiếp có tổng các phần tử đúng bằng `k`.
//
// Ý tưởng giải thuật (Prefix Sum + Hash Map):
// - Gọi `prefixSum` là tổng các phần tử từ đầu mảng đến chỉ số hiện tại `i`.
// - Một mảng con `(j, i]` có tổng bằng `k` khi và chỉ khi tồn tại tổng tiền tố trước đó bằng `prefixSum - k`.
// - Lưu tần suất của các tổng tiền tố đã gặp vào `prefixCount` (khởi tạo `prefixCount[0] = 1`
//   để tính cả các mảng con bắt đầu ngay từ chỉ số 0).
func subarraySum(nums []int, k int) int {
	prefixCount := make(map[int]int, len(nums)+1)
	prefixCount[0] = 1

	count := 0
	prefixSum := 0

	for _, num := range nums {
		prefixSum += num
		if freq, exists := prefixCount[prefixSum-k]; exists {
			count += freq
		}
		prefixCount[prefixSum]++
	}

	return count
}
