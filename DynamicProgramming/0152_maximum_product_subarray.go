package dynamicprogramming

// Problem: 152. Maximum Product Subarray
// Difficulty: Medium
// Link: https://leetcode.com/problems/maximum-product-subarray/
//
// Time Complexity: O(n) - Duyệt mảng một lần duy nhất.
// Space Complexity: O(1) - Chỉ sử dụng các biến lưu tích lớn nhất và nhỏ nhất tạm thời.

// maxProduct tìm mảng con liên tiếp khác rỗng có tích lớn nhất.
//
// Ý tưởng giải thuật (Dynamic Programming):
// - Khác với tổng lớn nhất, một số âm nhân với một tích âm rất nhỏ lại tạo thành tích dương lớn.
// - Vì vậy tại mỗi vị trí `i`, cần đồng thời theo dõi:
//   + `curMax`: tích lớn nhất của mảng con kết thúc tại `i`.
//   + `curMin`: tích nhỏ nhất của mảng con kết thúc tại `i`.
// - Nếu `nums[i] < 0`, vai trò lớn nhất và nhỏ nhất đảo ngược nên ta hoán đổi `curMax` và `curMin` trước khi nhân.
func maxProduct(nums []int) int {
	res := nums[0]
	curMax, curMin := nums[0], nums[0]

	for i := 1; i < len(nums); i++ {
		x := nums[i]
		if x < 0 {
			curMax, curMin = curMin, curMax
		}

		if p := curMax * x; p > x {
			curMax = p
		} else {
			curMax = x
		}

		if p := curMin * x; p < x {
			curMin = p
		} else {
			curMin = x
		}

		if curMax > res {
			res = curMax
		}
	}

	return res
}
