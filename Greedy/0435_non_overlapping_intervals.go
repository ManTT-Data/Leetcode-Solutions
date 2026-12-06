package greedy

import "sort"

// Problem: 435. Non-overlapping Intervals
// Difficulty: Medium
// Link: https://leetcode.com/problems/non-overlapping-intervals/
//
// Time Complexity: O(n log n) - Chi phí sắp xếp mảng các khoảng theo điểm kết thúc.
// Space Complexity: O(log n) - Không gian ngăn xếp phụ phục vụ thuật toán sắp xếp.

// eraseOverlapIntervals tìm số lượng tối thiểu các khoảng cần loại bỏ
// để các khoảng còn lại không giao nhau (chạm biên vẫn được coi là không giao nhau).
//
// Ý tưởng giải thuật (Tham lam - Activity Selection):
// 1. Sắp xếp các khoảng tăng dần theo thời điểm kết thúc `interval[1]`.
//    Chọn khoảng kết thúc sớm nhất giúp chừa lại nhiều không gian nhất cho các khoảng tiếp theo.
// 2. Giữ khoảng đầu tiên với `prevEnd = intervals[0][1]`.
// 3. Duyệt từ khoảng thứ hai trở đi:
//    - Nếu `intervals[i][0] < prevEnd`: giao với khoảng đang giữ -> cần loại bỏ (`removed++`).
//    - Ngược lại: không giao nhau -> giữ khoảng này và cập nhật `prevEnd = intervals[i][1]`.
func eraseOverlapIntervals(intervals [][]int) int {
	if len(intervals) <= 1 {
		return 0
	}

	sort.Slice(intervals, func(i, j int) bool {
		return intervals[i][1] < intervals[j][1]
	})

	removed := 0
	prevEnd := intervals[0][1]

	for i := 1; i < len(intervals); i++ {
		if intervals[i][0] < prevEnd {
			removed++
		} else {
			prevEnd = intervals[i][1]
		}
	}

	return removed
}
