package array

// Problem: 238. Product of Array Except Self
// Difficulty: Medium
// Link: https://leetcode.com/problems/product-of-array-except-self/
//
// Time Complexity: O(n) - Duyệt mảng 2 lượt (trái sang phải và phải sang trái).
// Space Complexity: O(1) - Không tính mảng kết quả trả về, chỉ dùng thêm biến `suffix`.

// productExceptSelf trả về mảng `res` sao cho `res[i]` bằng tích của tất cả các phần tử
// trong `nums` ngoại trừ `nums[i]`, không sử dụng phép chia.
//
// Ý tưởng giải thuật (Prefix & Suffix Product):
// 1. Lượt 1 (trái -> phải): Lưu tích các phần tử đứng trước `i` (prefix product) vào `res[i]`.
// 2. Lượt 2 (phải -> trái): Duy trì biến `suffix` là tích các phần tử đứng sau `i`,
//    nhân dồn `res[i] *= suffix` rồi cập nhật `suffix *= nums[i]`.
func productExceptSelf(nums []int) []int {
	n := len(nums)
	res := make([]int, n)

	prefix := 1
	for i := 0; i < n; i++ {
		res[i] = prefix
		prefix *= nums[i]
	}

	suffix := 1
	for i := n - 1; i >= 0; i-- {
		res[i] *= suffix
		suffix *= nums[i]
	}

	return res
}
