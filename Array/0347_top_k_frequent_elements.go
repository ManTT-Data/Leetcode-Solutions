package array

// Problem: 347. Top K Frequent Elements
// Difficulty: Medium
// Link: https://leetcode.com/problems/top-k-frequent-elements/
//
// Time Complexity: O(n) - Đếm tần suất mất O(n) và gom nhóm theo tần suất (Bucket Sort) mất O(n).
// Space Complexity: O(n) - Lưu bảng băm tần suất và mảng `buckets` kích thước `n + 1`.

// topKFrequent trả về `k` phần tử xuất hiện nhiều lần nhất trong mảng `nums`.
//
// Ý tưởng giải thuật (Bucket Sort theo tần suất):
// 1. Dùng `freqMap` đếm số lần xuất hiện của mỗi phần tử trong `nums`.
// 2. Tạo mảng `buckets` có độ dài `len(nums) + 1`, trong đó `buckets[f]` chứa danh sách các số có tần suất `f`.
// 3. Duyệt ngược `f` từ `len(nums)` về `1`, thu thập các phần tử cho đến khi đủ `k` phần tử.
func topKFrequent(nums []int, k int) []int {
	freqMap := make(map[int]int, len(nums))
	for _, num := range nums {
		freqMap[num]++
	}

	buckets := make([][]int, len(nums)+1)
	for num, freq := range freqMap {
		buckets[freq] = append(buckets[freq], num)
	}

	res := make([]int, 0, k)
	for freq := len(buckets) - 1; freq >= 1 && len(res) < k; freq-- {
		for _, num := range buckets[freq] {
			res = append(res, num)
			if len(res) == k {
				return res
			}
		}
	}

	return res
}
