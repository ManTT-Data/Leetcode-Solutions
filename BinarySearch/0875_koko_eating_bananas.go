package binarysearch

// Problem: 875. Koko Eating Bananas
// Difficulty: Medium
// Link: https://leetcode.com/problems/koko-eating-bananas/
//
// Time Complexity: O(n * log(max(piles))) - Tìm kiếm nhị phân tốc độ ăn trên `[1, maxPile]`, mỗi bước kiểm tra mất O(n).
// Space Complexity: O(1) - Chỉ sử dụng các biến nguyên cố định.

// minEatingSpeed tìm tốc độ ăn nhỏ nhất `k` (số quả chuối mỗi giờ) để Koko có thể ăn hết
// toàn bộ các nải chuối `piles` trong vòng tối đa `h` giờ.
//
// Ý tưởng giải thuật (Binary Search on Answer):
// - Tính đơn điệu: Nếu tốc độ `k` đủ ăn hết trong `<= h` giờ thì mọi tốc độ `k' > k` cũng đủ.
// - Khoảng tìm kiếm của `k` là `[1, max(piles)]`.
// - Với một tốc độ thử `mid`, thời gian ăn nải `p` là `ceil(p / mid) = (p + mid - 1) / mid`.
//   + Nếu tổng số giờ `<= h`: `mid` hợp lệ, thu hẹp `right = mid` để tìm tốc độ nhỏ hơn.
//   + Ngược lại: tốc độ quá chậm, tăng `left = mid + 1`.
func minEatingSpeed(piles []int, h int) int {
	left, right := 1, 1
	for _, p := range piles {
		if p > right {
			right = p
		}
	}

	for left < right {
		mid := left + (right-left)/2
		hours := 0
		for _, p := range piles {
			hours += (p + mid - 1) / mid
		}

		if hours <= h {
			right = mid
		} else {
			left = mid + 1
		}
	}

	return left
}
