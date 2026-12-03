package greedy

// Problem: 45. Jump Game II
// Difficulty: Medium
// Link: https://leetcode.com/problems/jump-game-ii/
//
// Time Complexity: O(n) - Duyệt mảng đúng một lần duy nhất.
// Space Complexity: O(1) - Chỉ dùng 3 biến nguyên `jumps`, `currEnd`, `farthest`.

// jump tính số lần nhảy ít nhất để đi từ chỉ số 0 đến chỉ số `len(nums)-1`.
//
// Ý tưởng giải thuật (Greedy - BFS Window):
// - Xem mỗi lần nhảy như một "tầng" BFS:
//   + `currEnd`: biên xa nhất của bước nhảy hiện tại.
//   + `farthest`: vị trí xa nhất có thể vươn tới từ các vị trí trong tầng hiện tại.
// - Duyệt `i` từ `0` đến `len(nums)-2`:
//   + Cập nhật `farthest = max(farthest, i + nums[i])`.
//   + Khi `i == currEnd`: đã duyệt hết tầm của bước nhảy hiện tại, tăng `jumps++`
//     và mở rộng `currEnd = farthest` (có thể dừng sớm nếu `currEnd >= len(nums)-1`).
func jump(nums []int) int {
	jumps := 0
	currEnd := 0
	farthest := 0

	for i := 0; i < len(nums)-1; i++ {
		if reach := i + nums[i]; reach > farthest {
			farthest = reach
		}

		if i == currEnd {
			jumps++
			currEnd = farthest
			if currEnd >= len(nums)-1 {
				break
			}
		}
	}

	return jumps
}
